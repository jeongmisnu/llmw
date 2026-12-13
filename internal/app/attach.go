package app

// attach: 이미지를 문서가 속한 범위의 assets/에 넣는다 (SPEC-doc-images).

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "attach", usage: "attach <ID> <image file> [--alt \"what it shows\"] [--name short-name]",
		summary: "copy an image into the document's assets/ folder and print the Markdown line (with --alt, add it to the document)", v1: true, run: cmdAttach})
}

// slugName은 파일 이름에 쓸 짧은 이름: 글자·숫자·-·_만 남긴다 (Windows가 담지 못하는 글자도 빠진다).
func slugName(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-_")
}

func cmdAttach(e *Env) int {
	fs := newFlags(e, "attach")
	alt := fs.String("alt", "", "alt text: what the picture shows. With it, the image line is added to the end of the document")
	name := fs.String("name", "", "short name for the file (default: the file's own name)")
	o := addChangeFlags(fs)
	args, err := parse(fs, e.Args)
	if err != nil || len(args) != 2 {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("attach").usage))
		return ExitUsage
	}
	r, w, d, code := e.docArg(args[0])
	if d == nil {
		return code
	}
	src := args[1]
	ext := strings.ToLower(filepath.Ext(src))
	if store.ImageType(ext) == "" {
		return e.fail(fmt.Errorf(T("%s: unsupported image format (use %s)"), src, strings.Join(store.ImageExts(), " ")))
	}
	b, err := store.ReadFile(src)
	if err != nil {
		return e.fail(err)
	}
	if max := store.ImageMaxBytes(r.Root); int64(len(b)) > max {
		return e.fail(fmt.Errorf(T("%s: %s is over the size limit of %d MB. Make it smaller, or raise image_max_mb in .llmw/config"), src, sizeText(int64(len(b))), max>>20))
	}
	slug := *name
	if slug == "" {
		slug = strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
	}
	slug = slugName(slug)
	if slug == "" {
		slug = "image"
	}
	base := d.ID + "-" + slug + ext
	rel := path.Join(wiki.AssetsDir, base)
	if d.Scope != wiki.Common {
		rel = path.Join("projects", d.Scope, rel)
	}
	full := filepath.Join(r.Root, filepath.FromSlash(rel))
	// 같은 이름(대소문자만 다른 것 포함)이 있으면: 같은 내용이면 그대로 쓰고, 다르면 멈춘다.
	if entries, err := os.ReadDir(filepath.Dir(full)); err == nil {
		for _, en := range entries {
			if !strings.EqualFold(en.Name(), base) {
				continue
			}
			old, err := store.ReadFile(filepath.Join(filepath.Dir(full), en.Name()))
			if err == nil && en.Name() == base && store.HashBytes(old) == store.HashBytes(b) {
				fmt.Fprintf(e.Out, T("%s: already there with the same content\n"), rel)
				break
			}
			return e.fail(fmt.Errorf(T("%s already exists (%s). Pick another name with --name"), rel, en.Name()))
		}
	}
	if err := writeFile(r.Root, rel, b); err != nil {
		return e.fail(err)
	}
	target, err := filepath.Rel(filepath.Dir(filepath.FromSlash(d.Path)), filepath.FromSlash(rel))
	if err != nil {
		return e.fail(err)
	}
	target = filepath.ToSlash(target)
	altText := strings.TrimSpace(strings.NewReplacer("[", "(", "]", ")", "\n", " ").Replace(*alt))
	line := fmt.Sprintf("![%s](%s)", altText, target)
	fmt.Fprintf(e.Out, T("%s: %s (%s)\n"), wiki.Ref(d, r.Key), rel, sizeText(int64(len(b))))
	if altText == "" {
		fmt.Fprintln(e.Out, T("add this line where the image belongs, with alt text that says what it shows:"))
		fmt.Fprintln(e.Out, line)
		return e.reindex(r.Root)
	}
	if wiki.Finished[d.Status] {
		fmt.Fprintln(e.Out, T("finished document: not added. Ask the user, then add this line with llmw fix:"))
		fmt.Fprintln(e.Out, line)
		return e.reindex(r.Root)
	}
	text, err := w.ReadDoc(d)
	if err != nil {
		return e.fail(err)
	}
	if *o.note == "" {
		*o.note = T("image added")
	}
	c := change{old: text, new_: strings.TrimRight(text, "\n") + "\n\n" + line + "\n", hasText: true}
	if _, code := apply(e, w, d, c, o); code != ExitOK {
		return code
	}
	fmt.Fprintf(e.Out, T("added to the end of %s: %s\n"), wiki.Ref(d, r.Key), line)
	return e.reindex(r.Root)
}
