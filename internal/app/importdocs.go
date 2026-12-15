package app

// import: 이미 쓰던 README·docs 폴더·노션 내보내기를 위키 문서로 가져온다 (SPEC-llmw-import).
//   llmw import <folder|file|zip>       미리보기 + 계획 파일 (위키는 그대로)
//   llmw import --apply [--plan file]    계획대로 문서를 만들고 빠진 줄을 대조해 대응표 LOG를 남긴다
// 원본은 읽기만 한다. 원문은 요약하지 않고 줄 하나 빠짐없이 옮긴다. 요약은 가져온 뒤 AI가 쓴다.

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "import", usage: "import <folder|file|zip> [--plan file] | import --apply [--plan file]",
		summary: "bring existing Markdown docs (README, docs/, a Notion export) into the wiki: preview first, then --apply", v1: true, run: cmdImport})
}

// importField는 가져온 문서가 원본 경로를 적는 머리말 필드. (source는 관계 필드라 ID만 담는다.)
const importField = "imported_from"

// importKinds는 계획에서 고를 수 있는 종류.
var importKinds = []string{"spec", "plan", "adr", "q", "skip"}

var (
	notionIDRE  = regexp.MustCompile(`\s+[0-9a-f]{32}$`)
	mdLinkRE    = regexp.MustCompile(`\[([^\[\]\n]*)\]\(([^()\s]+)(?:\s+"[^"\n]*")?\)`)
	wikiLinkRE  = regexp.MustCompile(`\s*\(\[\[[^\[\]\n]+\]\]\)`)
	nameCharsRE = regexp.MustCompile(`[^a-z0-9]+`)
	fenceRE     = regexp.MustCompile("^\\s*(```|~~~)")
)

// ---------- 원본 읽기 ----------

// importSource는 가져올 원본: 폴더, 파일 하나, 또는 zip.
type importSource struct {
	from    string   // 받은 경로 (절대)
	files   []string // 가져올 Markdown 파일 (원본 기준 / 경로, 정렬)
	skipped []importSkip
	others  int // Markdown도 CSV도 아닌 파일 수
	read    func(rel string) ([]byte, error)
	exists  func(rel string) bool
}

type importSkip struct{ rel, why string }

func isMarkdown(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return ext == ".md" || ext == ".markdown"
}

// skipDir는 원본에서 들여다보지 않는 폴더.
func skipDir(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "node_modules" || name == "vendor"
}

func loadImportSource(from string) (*importSource, error) {
	abs, err := filepath.Abs(from)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	src := &importSource{from: abs}
	switch {
	case st.IsDir():
		return src, src.walkDir(abs)
	case strings.EqualFold(filepath.Ext(abs), ".zip"):
		return src, src.loadZip(abs)
	case isMarkdown(abs):
		dir := filepath.Dir(abs)
		src.files = []string{filepath.Base(abs)}
		src.setDir(dir)
		return src, nil
	}
	return nil, fmt.Errorf(T("%s: give a folder, a Markdown file (.md) or a .zip export"), from)
}

func (s *importSource) setDir(dir string) {
	s.read = func(rel string) ([]byte, error) {
		return os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	}
	s.exists = func(rel string) bool {
		st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
		return err == nil && st.Mode().IsRegular()
	}
}

func (s *importSource) note(rel, name string) {
	switch {
	case isMarkdown(name):
		s.files = append(s.files, rel)
	case strings.EqualFold(path.Ext(name), ".csv"):
		s.skipped = append(s.skipped, importSkip{rel, T("table (CSV): not imported. Notion also exports each row as its own page")})
	default:
		s.others++
	}
}

func (s *importSource) walkDir(dir string) error {
	s.setDir(dir)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == dir {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if skipDir(d.Name()) {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(p, store.Dir)); err == nil { // 다른 위키
				s.skipped = append(s.skipped, importSkip{rel + "/", T("an llmw wiki")})
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !d.Type().IsRegular() {
			return nil
		}
		s.note(rel, d.Name())
		return nil
	})
	if _, err2 := os.Stat(filepath.Join(dir, store.Dir)); err2 == nil {
		return fmt.Errorf(T("%s is an llmw wiki. Give the folder of the documents to bring in"), dir)
	}
	sort.Strings(s.files)
	return err
}

// loadZip은 zip을 메모리로 읽는다. 노션은 큰 내보내기를 zip 안의 zip으로 나누므로 한 겹 더 연다.
func (s *importSource) loadZip(file string) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	all := map[string][]byte{}
	budget := zipMaxTotal
	if err := readZip(b, all, true, &budget); err != nil {
		return fmt.Errorf("%s: %v", file, err)
	}
	names := make([]string, 0, len(all))
	for n := range all {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		skip := false
		parts := strings.Split(n, "/")
		for _, part := range parts[:len(parts)-1] {
			skip = skip || skipDir(part)
		}
		base := parts[len(parts)-1]
		if skip || strings.HasPrefix(base, ".") {
			continue
		}
		s.note(n, base)
	}
	s.read = func(rel string) ([]byte, error) {
		if b, ok := all[rel]; ok {
			return b, nil
		}
		return nil, fs.ErrNotExist
	}
	s.exists = func(rel string) bool { _, ok := all[rel]; return ok }
	sort.Strings(s.files)
	return nil
}

// zip 하나에서 풀어 읽는 한도. 믿을 수 없는 내보내기 zip(zip 폭탄)이 메모리를 다 쓰지 않게.
var (
	zipMaxEntry int64 = 256 << 20 // 문서·이미지 파일 하나
	zipMaxTotal int64 = 1 << 30   // 모두 합쳐
)

func readZip(b []byte, out map[string][]byte, nested bool, budget *int64) error {
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := path.Clean(strings.ReplaceAll(f.Name, `\`, "/"))
		if strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") || name == ".." {
			continue
		}
		low := strings.ToLower(name)
		keep := isMarkdown(low) || store.ImageType(low) != "" || strings.HasSuffix(low, ".csv") || (nested && strings.HasSuffix(low, ".zip"))
		if !keep {
			out[name] = nil // 수만 센다
			continue
		}
		limit := zipMaxEntry
		if strings.HasSuffix(low, ".zip") || *budget < limit { // 안에 든 zip은 남은 한도까지 (노션의 큰 내보내기)
			limit = *budget
		}
		if limit < 0 {
			limit = 0
		}
		if f.UncompressedSize64 > uint64(limit) {
			return fmt.Errorf(T("%s: too large to import (over %d MB unpacked)"), name, limit>>20)
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		// 머리에 적힌 크기는 꾸밀 수 있으므로 실제로 읽는 양도 한도에서 끊는다
		data, err := io.ReadAll(io.LimitReader(rc, limit+1))
		rc.Close()
		if err != nil {
			return err
		}
		if int64(len(data)) > limit {
			return fmt.Errorf(T("%s: too large to import (over %d MB unpacked)"), name, limit>>20)
		}
		*budget -= int64(len(data))
		if strings.HasSuffix(low, ".zip") {
			if err := readZip(data, out, false, budget); err != nil {
				return fmt.Errorf("%s: %v", name, err)
			}
			continue
		}
		out[name] = data
	}
	return nil
}

func hashBytes(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])[:12]
}

// ---------- 원문 다루기 ----------

// cleanNotion은 노션 내보내기 이름 끝의 32자리 ID를 뺀다.
func cleanNotion(name string) string { return notionIDRE.ReplaceAllString(name, "") }

// sourceDoc은 원문을 읽은 결과.
type sourceDoc struct {
	title, summary string
	fromH1         bool
	h1             int    // 제목이 된 `# 제목` 줄 번호 (0부터), 없으면 -1
	fm             string // 원문 머리말 (--- 포함), 없으면 ""
	rest           string // 머리말 뒤 본문
}

// readSourceDoc은 원문의 머리말·제목·요약을 읽는다. 제목은 머리말 뒤 첫 `# 제목`, 머리말 title, 파일 이름 순.
func readSourceDoc(rel, text string) sourceDoc {
	sd := sourceDoc{h1: -1, rest: text}
	lines := strings.Split(text, "\n")
	skip := 0
	if len(lines) > 1 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if t := strings.TrimSpace(lines[i]); t == "---" || t == "..." {
				sd.fm = strings.Join(lines[:i+1], "\n")
				sd.rest = strings.Join(lines[i+1:], "\n")
				skip = i + 1
				break
			}
		}
	}
	meta := map[string]string{}
	if sd.fm != "" {
		for _, l := range lines[1 : skip-1] {
			k, v, ok := strings.Cut(l, ":")
			if ok && !strings.HasPrefix(l, " ") {
				meta[strings.ToLower(strings.TrimSpace(k))] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
		}
	}
	for i := skip; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "# ") {
			sd.title, sd.fromH1, sd.h1 = strings.TrimSpace(t[2:]), true, i
		}
		break
	}
	if sd.title == "" {
		sd.title = meta["title"]
	}
	if sd.title == "" {
		base := path.Base(rel)
		sd.title = cleanNotion(strings.TrimSuffix(base, path.Ext(base)))
	}
	sd.summary = meta["summary"]
	if sd.summary == "" {
		sd.summary = meta["description"]
	}
	return sd
}

// importName은 원본 경로로 만든 SPEC·PLAN 이름 (영문 소문자·숫자·-). 안 나오면 "".
func importName(rel string) string {
	rel = strings.TrimSuffix(rel, path.Ext(rel))
	var parts []string
	for i, p := range strings.Split(rel, "/") {
		p = cleanNotion(p)
		if i == 0 && (p == "docs" || p == "doc") && strings.Contains(rel, "/") {
			continue
		}
		parts = append(parts, p)
	}
	if n := len(parts); n > 1 && strings.EqualFold(parts[n-1], "readme") || n > 1 && strings.EqualFold(parts[n-1], "index") {
		parts = parts[:n-1]
	}
	name := strings.Trim(nameCharsRE.ReplaceAllString(strings.ToLower(strings.Join(parts, "-")), "-"), "-")
	if len(name) > 40 {
		name = strings.Trim(name[:40], "-")
	}
	return name
}

// metaSafe는 머리말 한 줄 값으로 쓸 수 있게 고친다 (#은 주석, [..]는 목록이 된다).
func metaSafe(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "#", "＃")), " ")
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		s = "(" + s[1:len(s)-1] + ")"
	}
	return s
}

// firstLine은 summary 임시값: 원문 첫 문단 한 줄.
func firstLine(text, fallback string) string {
	fence := false
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if fenceRE.MatchString(line) {
			fence = !fence
			continue
		}
		if fence || t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|") || strings.HasPrefix(t, "<") ||
			strings.HasPrefix(t, "![") || strings.HasPrefix(t, "---") || strings.HasPrefix(t, "===") {
			continue
		}
		t = strings.TrimLeft(t, "-*>+ ")
		t = mdLinkRE.ReplaceAllString(t, "$1")
		t = strings.NewReplacer("**", "", "__", "", "`", "").Replace(t)
		if t == "" {
			continue
		}
		if utf8.RuneCountInString(t) > 120 {
			r := []rune(t)
			t = string(r[:120]) + "…"
		}
		return metaSafe(t)
	}
	return metaSafe(fallback)
}

// eachTextPart는 코드 블록과 `코드`를 뺀 부분에만 f를 적용한다.
func eachTextPart(text string, f func(string) string) string {
	lines := strings.Split(text, "\n")
	fence := false
	for i, line := range lines {
		if fenceRE.MatchString(line) {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		parts := strings.Split(line, "`")
		for j := 0; j < len(parts); j += 2 {
			parts[j] = f(parts[j])
		}
		lines[i] = strings.Join(parts, "`")
	}
	return strings.Join(lines, "\n")
}

// localTarget은 원본 docRel에서 쓴 링크 대상을 원본 기준 경로로 푼다. 바깥 주소·앵커만이면 "".
func localTarget(docRel, target string) string {
	p, _, _ := strings.Cut(target, "#")
	p, _, _ = strings.Cut(p, "?")
	if p == "" || strings.Contains(p, ":") || strings.HasPrefix(p, "/") {
		return ""
	}
	if u, err := url.PathUnescape(p); err == nil {
		p = u
	}
	p = path.Join(path.Dir(docRel), p)
	if strings.HasPrefix(p, "../") || p == ".." {
		return ""
	}
	return p
}

// importImage는 문서가 가리키는 원본 이미지 하나.
type importImage struct {
	src, asset string // 원본 경로, 위키 기준 assets 경로
	data       []byte
}

// importedDoc은 가져올 문서 하나의 결과.
type importedDoc struct {
	row      importRow
	id, rel  string // 새 ID, 위키 기준 경로
	text     string // 원문
	body     string // 새 본문 (원문 부분)
	images   []importImage
	kept     []string // 그대로 둔 이미지 (바깥 주소, 크기 초과, 원본에 없음)
	checked  int
	missing  int
	src      sourceDoc
	firstOut string
}

// convert는 원문의 링크·이미지를 위키 것으로 바꾼다.
func (d *importedDoc) convert(src *importSource, ids map[string]string, assetBase string, docDir string, max int64, used map[string]bool) {
	lines := strings.Split(d.text, "\n")
	if d.src.h1 >= 0 && metaSafe(d.src.title) == d.row.title { // `# 제목` 줄은 문서 제목이 된다
		cut := d.src.h1 + 1
		if cut < len(lines) && strings.TrimSpace(lines[cut]) == "" { // 제목 밑 빈 줄도
			cut++
		}
		lines = append(append([]string{}, lines[:d.src.h1]...), lines[cut:]...)
	} else {
		d.src.h1 = -1
	}
	body := strings.Join(lines, "\n")
	if d.src.fm != "" { // 원문 머리말은 코드 블록으로 남긴다 (줄을 빼지 않는다)
		body = "```yaml\n" + d.src.fm + "\n```\n\n" + strings.TrimLeft(strings.TrimPrefix(body, d.src.fm), "\n")
	}
	srcRel := d.row.source
	byTarget := map[string]string{}
	body = eachTextPart(body, func(s string) string {
		s = wiki.ImageRE.ReplaceAllStringFunc(s, func(m string) string {
			sm := wiki.ImageRE.FindStringSubmatch(m)
			alt, target := sm[1], sm[2]
			p := localTarget(srcRel, target)
			if p == "" || store.ImageType(p) == "" || !src.exists(p) {
				d.kept = append(d.kept, target)
				return m
			}
			asset, ok := byTarget[p]
			if !ok {
				b, err := src.read(p)
				if err != nil || int64(len(b)) > max {
					d.kept = append(d.kept, target)
					return m
				}
				stem := slugName(cleanNotion(strings.TrimSuffix(path.Base(p), path.Ext(p))))
				if stem == "" {
					stem = "image"
				}
				ext := strings.ToLower(path.Ext(p))
				asset = path.Join(assetBase, d.id+"-"+stem+ext)
				for n := 2; used[strings.ToLower(asset)]; n++ {
					asset = path.Join(assetBase, d.id+"-"+stem+"-"+strconv.Itoa(n)+ext)
				}
				used[strings.ToLower(asset)] = true
				byTarget[p] = asset
				d.images = append(d.images, importImage{src: p, asset: asset, data: b})
			}
			relTo, _ := filepath.Rel(filepath.FromSlash(docDir), filepath.FromSlash(asset))
			if strings.TrimSpace(alt) == "" {
				alt = cleanNotion(strings.TrimSuffix(path.Base(p), path.Ext(p)))
			}
			return "![" + alt + "](" + filepath.ToSlash(relTo) + ")"
		})
		out := &strings.Builder{}
		last := 0
		for _, m := range mdLinkRE.FindAllStringSubmatchIndex(s, -1) {
			if m[0] > 0 && s[m[0]-1] == '!' {
				continue
			}
			p := localTarget(srcRel, s[m[4]:m[5]])
			id, ok := ids[p]
			if p == "" || !ok {
				continue
			}
			out.WriteString(s[last:m[0]])
			out.WriteString(s[m[2]:m[3]] + " ([[" + id + "]])")
			last = m[1]
		}
		out.WriteString(s[last:])
		return out.String()
	})
	d.body = body
}

// summary는 summary 임시값: 원문 머리말의 summary·description, 없으면 첫 문단 한 줄.
func (d *importedDoc) summary() string {
	if s := metaSafe(d.src.summary); s != "" {
		return s
	}
	return firstLine(d.src.rest, d.row.title)
}

// plainLine은 대조용으로 줄을 줄인다: 이미지는 빼고, 링크는 글만, [[ID]] 꼬리는 뺀다.
func plainLine(s string) string {
	s = wikiLinkRE.ReplaceAllString(s, "")
	s = wiki.ImageRE.ReplaceAllString(s, "")
	s = mdLinkRE.ReplaceAllString(s, "$1")
	return strings.Join(strings.Fields(s), " ")
}

// verify는 원문의 모든 줄이 순서대로 새 문서에 있는지 센다 (LOG-20261211-01의 줄 대조).
func (d *importedDoc) verify(written, title string) {
	var out []string
	_, body := wiki.ParseFrontMatter(written)
	for _, l := range strings.Split(body, "\n") {
		if p := plainLine(l); p != "" {
			out = append(out, p)
		}
	}
	i := 0
	for n, l := range strings.Split(d.text, "\n") {
		p := plainLine(l)
		if p == "" {
			continue
		}
		d.checked++
		if n == d.src.h1 { // 제목이 된 줄
			continue
		}
		j := i
		for j < len(out) && out[j] != p {
			j++
		}
		if j == len(out) {
			d.missing++
			continue
		}
		i = j + 1
	}
}

// ---------- 계획 파일 ----------

type importRow struct {
	kind, name, title, source string
	lines                     int
	hash                      string
}

type importPlan struct {
	from, scope string
	rows        []importRow
}

func defaultPlanPath(root string) string { return filepath.Join(root, store.Dir, "import-plan.tsv") }

func (p *importPlan) write(file string) error {
	var b strings.Builder
	b.WriteString("# " + T("llmw import plan. Change kind (spec plan adr q skip), name or title, then run: llmw import --apply") + "\n")
	b.WriteString("# from\t" + p.from + "\n")
	b.WriteString("# scope\t" + p.scope + "\n")
	b.WriteString("kind\tname\ttitle\tsource\tlines\thash\n")
	for _, r := range p.rows {
		name := r.name
		if name == "" {
			name = "-"
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%d\t%s\n", r.kind, name, strings.ReplaceAll(r.title, "\t", " "), r.source, r.lines, r.hash)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return store.WriteFile(file, []byte(b.String()), 0o644)
}

func readPlan(file string) (*importPlan, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf(T("no import plan at %s. Run llmw import <folder|file|zip> first"), file)
		}
		return nil, err
	}
	p := &importPlan{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if strings.HasPrefix(line, "# from\t") {
			p.from = strings.TrimPrefix(line, "# from\t")
			continue
		}
		if strings.HasPrefix(line, "# scope\t") {
			p.scope = strings.TrimPrefix(line, "# scope\t")
			continue
		}
		if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "kind\t") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			return nil, fmt.Errorf(T("%s line %d: needs 6 columns separated by tabs (kind name title source lines hash)"), file, n)
		}
		kind := strings.ToLower(strings.TrimSpace(f[0]))
		ok := false
		for _, k := range importKinds {
			ok = ok || k == kind
		}
		if !ok {
			return nil, fmt.Errorf(T("%s line %d: kind must be one of %s"), file, n, strings.Join(importKinds, " "))
		}
		lines, _ := strconv.Atoi(f[4])
		name := strings.TrimSpace(f[1])
		if name == "-" {
			name = ""
		}
		p.rows = append(p.rows, importRow{kind: kind, name: name, title: strings.TrimSpace(f[2]), source: f[3], lines: lines, hash: f[5]})
	}
	if p.from == "" || p.scope == "" {
		return nil, fmt.Errorf(T("%s: the '# from' or '# scope' line is missing"), file)
	}
	return p, sc.Err()
}

// ---------- 명령 ----------

func cmdImport(e *Env) int {
	fs := newFlags(e, "import")
	apply := fs.Bool("apply", false, "create the documents from the plan")
	planFile := fs.String("plan", "", "plan file (default: <wiki>/.llmw/import-plan.tsv)")
	args, err := parse(fs, e.Args)
	if err != nil || (*apply && len(args) != 0) || (!*apply && len(args) != 1) {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("import").usage))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	file := *planFile
	if file == "" {
		file = defaultPlanPath(r.Root)
	}
	if *apply {
		return importApply(e, r.Root, w, file)
	}
	return importPreview(e, r.Root, r.Key, w, args[0], file)
}

// importedSources는 범위에 이미 가져온 원본 → ID.
func importedSources(w *wiki.Wiki, key string) map[string]string {
	out := map[string]string{}
	if s := w.Scope(key); s != nil {
		for _, d := range s.Docs {
			if v := d.Meta.Get(importField); v != "" {
				out[v] = d.ID
			}
		}
	}
	return out
}

// sourceLabel은 머리말에 적는 원본 경로: 받은 경로의 이름 + 원본 기준 경로.
func sourceLabel(from, rel string) string {
	base := filepath.Base(from)
	if st, err := os.Stat(from); err == nil && !st.IsDir() && isMarkdown(from) {
		base = filepath.Base(filepath.Dir(from))
	}
	return metaSafe(base + "/" + rel)
}

func importPreview(e *Env, root, key string, w *wiki.Wiki, from, file string) int {
	src, err := loadImportSource(from)
	if err != nil {
		return e.fail(err)
	}
	if rel, err := filepath.Rel(root, src.from); err == nil && !strings.HasPrefix(rel, "..") {
		return e.fail(fmt.Errorf(T("%s is inside the wiki. Give the folder of the documents to bring in"), from))
	}
	done := importedSources(w, key)
	plan := &importPlan{from: src.from, scope: key}
	names := map[string]bool{}
	var already []string
	for _, rel := range src.files {
		if id, ok := done[sourceLabel(src.from, rel)]; ok {
			already = append(already, rel+" → "+id)
			continue
		}
		b, err := src.read(rel)
		if err != nil {
			return e.fail(err)
		}
		text := wiki.NormalizeNewlines(string(b))
		title := readSourceDoc(rel, text).title
		name := importName(rel)
		if name == "" {
			name = "doc"
		}
		base := name
		for n := 2; names[name] || w.Scope(key).Doc("SPEC-"+name) != nil; n++ {
			name = base + "-" + strconv.Itoa(n)
		}
		names[name] = true
		lines := strings.Count(strings.TrimRight(text, "\n"), "\n") + 1
		plan.rows = append(plan.rows, importRow{kind: "spec", name: name, title: metaSafe(title), source: rel, lines: lines, hash: hashBytes(b)})
	}
	p := e.paint(e.Out)
	fmt.Fprintf(e.Out, T("import preview: %s → %s (nothing is written to the wiki yet)\n"), src.from, key)
	for _, row := range plan.rows {
		fmt.Fprintf(e.Out, "  %s SPEC-%s  %s  %s\n", p.Label("+", p.Green), row.name, row.source, p.Label(fmt.Sprintf(T("(%d lines)"), row.lines), p.Dim))
	}
	for _, s := range src.skipped {
		fmt.Fprintf(e.Out, "  %s %s  %s\n", p.Label("-", p.Dim), s.rel, s.why)
	}
	for _, a := range already {
		fmt.Fprintf(e.Out, T("  = %s (already imported)\n"), a)
	}
	if src.others > 0 {
		fmt.Fprintf(e.Out, T("  other files not imported: %d (images come along when a document shows them)\n"), src.others)
	}
	if len(plan.rows) == 0 {
		fmt.Fprintln(e.Out, T("nothing to import"))
		return ExitOK
	}
	if err := plan.write(file); err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("%d document(s). Plan: %s\n"), len(plan.rows), file)
	fmt.Fprintln(e.Out, T("Show this list to the user. Change kind (spec plan adr q skip), name or title in the plan if needed."))
	fmt.Fprintln(e.Out, T("When the user agrees: llmw import --apply. The originals are only read, never changed."))
	return ExitOK
}

func importApply(e *Env, root string, w *wiki.Wiki, file string) int {
	plan, err := readPlan(file)
	if err != nil {
		return e.fail(err)
	}
	key := plan.scope
	if w.Scope(key) == nil {
		return e.fail(fmt.Errorf(T("no project '%s' (%s). See `llmw project list`"), key, file))
	}
	src, err := loadImportSource(plan.from)
	if err != nil {
		return e.fail(err)
	}
	done := importedSources(w, key)
	dir := wiki.ScopeDir(root, key)
	var docs []*importedDoc
	ids := map[string]string{}
	taken := map[string]bool{}
	next := map[string]int{}
	var problems []string
	for _, row := range plan.rows {
		if row.kind == "skip" {
			continue
		}
		if id, ok := done[sourceLabel(src.from, row.source)]; ok {
			problems = append(problems, fmt.Sprintf(T("%s: already imported as %s"), row.source, id))
			continue
		}
		b, err := src.read(row.source)
		if err != nil {
			problems = append(problems, fmt.Sprintf(T("%s: cannot read (%v)"), row.source, err))
			continue
		}
		if hashBytes(b) != row.hash {
			problems = append(problems, fmt.Sprintf(T("%s: changed since the preview"), row.source))
			continue
		}
		k := wiki.Kinds[row.kind]
		var id string
		if k.Mode == "name" {
			if !wiki.ValidName(row.name) {
				problems = append(problems, fmt.Sprintf(T("%s: name %q: use lowercase letters, digits and hyphens"), row.source, row.name))
				continue
			}
			id = k.Prefix + "-" + row.name
		} else {
			n, ok := next[row.kind]
			if !ok {
				first, err := wiki.NextID(dir, k, "")
				if err != nil {
					return e.fail(err)
				}
				n, _ = strconv.Atoi(strings.TrimPrefix(first, k.Prefix+"-"))
			}
			for {
				id = fmt.Sprintf("%s-%04d", k.Prefix, n)
				n++
				if w.Scope(key).Doc(id) == nil && !taken[id] {
					break
				}
			}
			next[row.kind] = n
		}
		if w.Scope(key).Doc(id) != nil || taken[id] {
			problems = append(problems, fmt.Sprintf(T("%s: %s already exists. Change the name in the plan"), row.source, id))
			continue
		}
		taken[id] = true
		text := wiki.NormalizeNewlines(string(b))
		title := row.title
		sd := readSourceDoc(row.source, text)
		if title == "" {
			title = metaSafe(sd.title)
		}
		d := &importedDoc{row: row, id: id, text: text, src: sd}
		d.rel = path.Join(strings.TrimPrefix(filepath.ToSlash(strings.TrimPrefix(dir, root)), "/"), k.Folder, id+".md")
		if k.Mode == "name" {
			d.rel = path.Join(path.Dir(d.rel), row.name+".md")
		}
		row.title = title
		d.row = row
		ids[row.source] = id
		docs = append(docs, d)
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(e.Err, "  "+p)
		}
		return e.fail(fmt.Errorf(T("nothing imported. Fix the plan, or preview again: llmw import %s"), plan.from))
	}
	if len(docs) == 0 {
		fmt.Fprintln(e.Out, T("nothing to import"))
		return ExitOK
	}
	assetBase := wiki.AssetsDir
	if key != wiki.Common {
		assetBase = path.Join("projects", key, wiki.AssetsDir)
	}
	used := map[string]bool{}
	if entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(assetBase))); err == nil {
		for _, en := range entries {
			used[strings.ToLower(path.Join(assetBase, en.Name()))] = true
		}
	}
	max := store.ImageMaxBytes(root)
	p := e.paint(e.Out)
	totalChecked, totalMissing := 0, 0
	for _, d := range docs {
		k := wiki.Kinds[d.row.kind]
		d.convert(src, ids, assetBase, path.Dir(d.rel), max, used)
		tmpl, err := wiki.Template(root, k.Name)
		if err != nil {
			return e.fail(fmt.Errorf(T("no template: %v"), err))
		}
		label := sourceLabel(src.from, d.row.source)
		ups := []wiki.Update{{Key: "id", Value: d.id}, {Key: "title", Value: d.row.title},
			{Key: "summary", Value: d.summary()}, {Key: importField, Value: label}}
		tm, _ := wiki.ParseFrontMatter(tmpl)
		for _, f := range []string{"date", "updated"} {
			if tm.Has(f) {
				ups = append(ups, wiki.Update{Key: f, Value: wiki.Today()})
			}
		}
		text, err := wiki.SetFields(tmpl, ups)
		if err != nil {
			return e.fail(err)
		}
		head := "## TL;DR\n- " + fmt.Sprintf(C("Imported as is from `%s` (llmw import); not summarized yet. Replace this line with a summary of up to 3 lines, and fix the summary field"), label) + "\n\n"
		if text, err = wiki.ReplaceBody(text, head+strings.TrimSpace(d.body)); err != nil {
			return e.fail(err)
		}
		for _, im := range d.images {
			if err := writeFile(root, im.asset, im.data); err != nil {
				return e.fail(err)
			}
		}
		if err := writeFile(root, d.rel, []byte(text)); err != nil {
			return e.fail(err)
		}
		d.verify(text, d.row.title)
		totalChecked += d.checked
		totalMissing += d.missing
		note := fmt.Sprintf(T("%d lines checked, %d missing"), d.checked, d.missing)
		if len(d.images) > 0 {
			note += fmt.Sprintf(T(", %d image(s)"), len(d.images))
		}
		mark := p.Label("+", p.Green)
		if d.missing > 0 {
			mark = p.Label("!", p.Red)
		}
		fmt.Fprintf(e.Out, "%s %s %s  ← %s  %s\n", mark, wiki.Ref(&wiki.Doc{ID: d.id, Scope: key}, wiki.Common), d.rel, d.row.source, p.Label("("+note+")", p.Dim))
		if len(d.kept) > 0 {
			fmt.Fprintf(e.Out, T("  images left as they were (outside address, too big or not found): %s\n"), strings.Join(d.kept, ", "))
		}
	}
	logID, logRel, err := importLog(root, key, plan.from, docs)
	if err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("+ %s %s (the table of what went where)\n"), logID, logRel)
	fmt.Fprintf(e.Out, T("checked %d lines of %d document(s): %d missing\n"), totalChecked, len(docs), totalMissing)
	if totalMissing > 0 {
		fmt.Fprintln(e.Out, T("Some lines are missing: the documents marked ! are not finished. Tell the user before going on."))
	}
	os.Remove(file)
	fmt.Fprintln(e.Out, T("The originals were not changed. Next: read each new document, write its TL;DR and summary, then llmw save."))
	return e.reindex(root)
}

// importLog는 대응표를 담은 LOG 문서를 만든다.
func importLog(root, key, from string, docs []*importedDoc) (string, string, error) {
	dir := wiki.ScopeDir(root, key)
	k := wiki.Kinds["log"]
	id, err := wiki.NextID(dir, k, "")
	if err != nil {
		return "", "", err
	}
	tmpl, err := wiki.Template(root, k.Name)
	if err != nil {
		return "", "", err
	}
	checked, missing := 0, 0
	var ids []string
	for _, d := range docs {
		checked += d.checked
		missing += d.missing
		ids = append(ids, d.id)
	}
	base := metaSafe(filepath.Base(from))
	ups := []wiki.Update{{Key: "id", Value: id},
		{Key: "title", Value: fmt.Sprintf(C("Imported existing documents from %s"), base)},
		{Key: "summary", Value: fmt.Sprintf(C("llmw import brought in %d document(s); %d lines checked, %d missing. Table of source → ID"), len(docs), checked, missing)},
		{Key: "related", Value: wiki.FormatList(ids)}}
	tm, _ := wiki.ParseFrontMatter(tmpl)
	for _, f := range []string{"date", "updated"} {
		if tm.Has(f) {
			ups = append(ups, wiki.Update{Key: f, Value: wiki.Today()})
		}
	}
	text, err := wiki.SetFields(tmpl, ups)
	if err != nil {
		return "", "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "- %s\n", fmt.Sprintf(C("Done: brought in %d document(s) from `%s` with llmw import. The originals were only read, not changed or deleted"), len(docs), base))
	fmt.Fprintf(&b, "- %s\n", fmt.Sprintf(C("Check: every non-empty line of each original was looked up in order in its new document: %d checked, %d missing"), checked, missing))
	fmt.Fprintf(&b, "- %s\n\n", C("Next: write the TL;DR and summary of each new document. Whether to delete or change the originals is the user's call"))
	fmt.Fprintf(&b, "| %s | %s | %s | %s |\n| --- | --- | --- | --- |\n", C("Source"), C("Wiki"), C("Lines checked"), C("Missing"))
	for _, d := range docs {
		fmt.Fprintf(&b, "| `%s` | [[%s]] | %d | %d |\n", strings.ReplaceAll(d.row.source, "|", "\\|"), d.id, d.checked, d.missing)
	}
	if text, err = wiki.ReplaceBody(text, b.String()); err != nil {
		return "", "", err
	}
	rel := path.Join(strings.TrimPrefix(filepath.ToSlash(strings.TrimPrefix(dir, root)), "/"), k.Folder, id+".md")
	if err := writeFile(root, rel, []byte(text)); err != nil {
		return "", "", err
	}
	return id, rel, nil
}
