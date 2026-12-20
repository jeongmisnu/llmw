package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/dict"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 문서 안 항목별 기획 상태 (위키 SPEC-item-status, ADR-0031·0035·0036).
// 항목 = 마크다운 제목 하나. 상태는 범위 사전(.llmw/dict.json)의 항목 줄에 ID별로 둔다.
// 사전에 상태가 없는 항목은 가장 가까운 윗 제목의 상태, 그것도 없으면 문서 status를 따른다.

// docItems는 문서 하나의 제목과 그 범위 사전.
type docItems struct {
	d    *wiki.Doc
	text string
	hs   []wiki.Heading
	dir  string     // 범위 폴더 (사전 자리)
	dict *dict.File // 범위 사전 (없으면 빈 사전)
	rows map[string]*dict.Item
}

func loadItems(w *wiki.Wiki, d *wiki.Doc) (*docItems, error) {
	text, err := w.ReadDoc(d)
	if err != nil {
		return nil, err
	}
	s := w.Scope(d.Scope)
	if s == nil {
		return nil, fmt.Errorf(T("no project '%s'"), d.Scope)
	}
	f, err := dict.Load(s.Dir)
	if f == nil {
		return nil, err
	}
	di := &docItems{d: d, text: text, hs: wiki.DocHeadings(text), dir: s.Dir, dict: f, rows: map[string]*dict.Item{}}
	for i := range f.Items {
		if f.Items[i].Doc == d.ID {
			di.rows[f.Items[i].ID] = &f.Items[i]
		}
	}
	return di, nil
}

// hasItems는 사전에 이 문서의 항목 상태가 하나라도 있는지. 없으면 출력은 지금과 같다.
func (di *docItems) hasItems() bool {
	for _, r := range di.rows {
		if r.State != "" {
			return true
		}
	}
	return false
}

// state는 제목 i의 상태: 자기 사전 줄 → 윗 제목 → 문서 기본값. explicit은 자기 줄에 상태가 있는지.
func (di *docItems) state(i int) (state, by string, explicit bool) {
	for j := i; j >= 0; j = di.hs[j].Parent {
		if id := di.hs[j].ID; id != "" {
			if r := di.rows[id]; r != nil && r.State != "" {
				return r.State, r.SupersededBy, j == i
			}
		}
	}
	return wiki.DocDefaultState(di.d.Status), "", false
}

// stateAt은 줄 번호 n(파일 기준)이 속한 항목의 상태. 첫 제목 앞이면 문서 기본값.
func (di *docItems) stateAt(n int) (state, by string, at int) {
	at = wiki.InnermostAt(di.hs, n)
	if at < 0 {
		return wiki.DocDefaultState(di.d.Status), "", -1
	}
	state, by, _ = di.state(at)
	return state, by, at
}

// stateLabel은 상태를 사용자 언어로 ("확정", "대체 → SPEC-x#i2").
func stateLabel(state, by string) string {
	l := map[string]string{"proposed": T("proposed"), "confirmed": T("confirmed"), "superseded": T("superseded"), "deprecated": T("stopped")}[state]
	if l == "" {
		l = state
	}
	if by != "" {
		l += " → " + by
	}
	return l
}

// counts는 문서의 제목별 상태 집계 ("확정 3 · 제안 1"). 상태를 적은 제목과 그 하위 제목을 센다.
func (di *docItems) counts() string {
	n := map[string]int{}
	for i := range di.hs {
		s, _, _ := di.state(i)
		n[s]++
	}
	var parts []string
	for _, s := range []string{"confirmed", "proposed", "superseded", "deprecated"} {
		if n[s] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", stateLabel(s, ""), n[s]))
		}
	}
	return strings.Join(parts, " · ")
}

// splitAddr는 "SPEC-x#i3" → "SPEC-x", "i3". #이 없으면 ref는 "".
func splitAddr(arg string) (string, string) {
	doc, ref, _ := strings.Cut(arg, "#")
	return doc, ref
}

// heading은 # 뒤(i3 또는 제목 글)로 제목을 찾는다.
func (di *docItems) heading(ref string) (int, error) {
	switch i := wiki.FindHeading(di.hs, ref); i {
	case -1:
		return -1, fmt.Errorf(T("%s has no heading %q (see llmw show %s --parts)"), di.d.ID, ref, di.d.ID)
	case -2:
		return -1, fmt.Errorf(T("%s has more than one heading %q. Use its item ID (llmw show %s --parts)"), di.d.ID, ref, di.d.ID)
	default:
		return i, nil
	}
}

// textFinished는 문서 글에서 old가 있는 줄들이 끝맺은 항목에 걸치는지. 사전에 이 문서 항목이 없으면 ok=false (문서 단위 규칙 그대로).
func textFinished(w *wiki.Wiki, d *wiki.Doc, text, old string) (finished, ok bool) {
	di, err := loadItems(w, d)
	if err != nil || !di.hasItems() {
		return false, false
	}
	i := strings.Index(text, old)
	if i < 0 {
		return false, false
	}
	a := strings.Count(text[:i], "\n") + 1
	b := a + strings.Count(old, "\n")
	for n := a; n <= b; n++ {
		if s, _, _ := di.stateAt(n); wiki.FinishedItem[s] {
			return true, true
		}
	}
	return false, true
}

// docHasState는 문서 기본 상태나 항목 하나라도 state인지 (find --state의 머리말 결과 거르기).
func docHasState(w *wiki.Wiki, d *wiki.Doc, state string) bool {
	if wiki.DocDefaultState(d.Status) == state {
		return true
	}
	di, err := loadItems(w, d)
	if err != nil {
		return false
	}
	for i := range di.hs {
		if s, _, _ := di.state(i); s == state {
			return true
		}
	}
	return false
}

// ---------- show ----------

// annotate는 숨김 ID가 있는 제목 줄 끝에 상태를 붙인다 (출력에만, 파일은 그대로).
func (di *docItems) annotate(text string, from int) string {
	if !di.hasItems() {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, h := range di.hs {
		if h.ID == "" {
			continue
		}
		k := h.Line - from
		if k < 0 || k >= len(lines) {
			continue
		}
		s, by, _ := di.state(i)
		lines[k] += " [" + stateLabel(s, by) + "]"
	}
	return strings.Join(lines, "\n")
}

// showItem은 항목 하나(제목부터 하위 제목까지)만 찍는다: llmw show SPEC-x#i3.
func showItem(e *Env, w *wiki.Wiki, d *wiki.Doc, ref string) int {
	di, err := loadItems(w, d)
	if err != nil {
		return e.fail(err)
	}
	i, err := di.heading(ref)
	if err != nil {
		return e.fail(err)
	}
	h := di.hs[i]
	s, by, _ := di.state(i)
	lines := strings.Split(di.text, "\n")
	addr := d.ID + "#" + h.ID
	if h.ID == "" {
		addr = d.ID + "#" + h.Title
	}
	fmt.Fprintf(e.Out, "# %s:%d-%d · %s [%s]\n", d.Path, h.Line, h.End, addr, stateLabel(s, by))
	body := strings.Join(lines[h.Line-1:h.End], "\n")
	fmt.Fprintln(e.Out, di.annotate(body, h.Line))
	return ExitOK
}

// showParts는 항목 상태 표: 제목마다 한 줄.
func showParts(e *Env, w *wiki.Wiki, d *wiki.Doc) int {
	di, err := loadItems(w, d)
	if err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("# %s items (document status %s)\n"), d.ID, d.Status)
	for i, h := range di.hs {
		s, by, explicit := di.state(i)
		id := h.ID
		if id == "" {
			id = "-"
		}
		mark := ""
		if !explicit {
			mark = T(" (inherited)")
		}
		fmt.Fprintf(e.Out, "%s%s %s %s [%s]%s\n", strings.Repeat("  ", h.Level-1), strings.Repeat("#", h.Level), id, h.Title, stateLabel(s, by), mark)
	}
	return ExitOK
}

// ---------- set / supersede ----------

// itemChange는 항목 상태 변경: 새 상태와 대체한 곳.
type itemChange struct {
	state, by string // 새 상태, 대체한 곳
}

// setItem은 항목 하나의 상태를 바꾼다 (사전 줄). 제목에 숨김 ID가 없으면 붙인다.
// 끝맺은 항목을 바꾸거나 확정·대체·중단으로 바꾸면 사용자 허락이 있어야 한다 (ADR-0006, ADR-0036).
func setItem(e *Env, w *wiki.Wiki, d *wiki.Doc, ref string, ch itemChange, o changeOpts) (string, int) {
	if !wiki.ItemStates[ch.state] {
		return "", e.fail(fmt.Errorf(T("item status must be one of %s"), strings.Join(wiki.SortedKeys(wiki.ItemStates), " ")))
	}
	di, err := loadItems(w, d)
	if err != nil {
		return "", e.fail(err)
	}
	if di.dict == nil {
		return "", e.fail(errors.New("no dictionary"))
	}
	i, err := di.heading(ref)
	if err != nil {
		return "", e.fail(err)
	}
	h := di.hs[i]
	cur, curBy, _ := di.state(i)
	if cur == ch.state && curBy == ch.by && h.ID != "" && di.rows[h.ID] != nil && di.rows[h.ID].State != "" {
		return T(" (nothing changed)"), ExitOK
	}
	var grant *grantUse
	if wiki.FinishedItem[cur] || wiki.FinishedItem[ch.state] {
		var code int
		what := fmt.Sprintf(T("item status change (%s: %s → %s)"), h.Title, cur, ch.state)
		if grant, code = needGrant(e, w.Root, d, what); grant == nil {
			return "", code
		}
	}
	tag := ""
	if h.ID == "" {
		used := []string{}
		for _, it := range di.dict.Items {
			if it.Doc == d.ID {
				used = append(used, it.ID)
			}
		}
		h.ID = wiki.NextItemID(di.hs, used)
		lines := strings.Split(di.text, "\n")
		oldLine := lines[h.Line-1]
		newText := wiki.AddItemID(di.text, h.Line, h.ID)
		newLine := strings.Split(newText, "\n")[h.Line-1]
		if strings.Count(di.text, oldLine+"\n") == 1 {
			// 숨김 ID 붙이기는 뜻이 바뀌지 않는 표기 수정이다 (ADR-0031): 끝맺은 문서면 이력에 남기고 알린다.
			t, code := apply(e, w, d, change{old: oldLine + "\n", new_: newLine + "\n", hasText: true, typoLike: true}, o)
			if code != ExitOK {
				return "", code
			}
			tag += t
		} else if err := w.WriteDoc(d, newText); err != nil {
			return "", e.fail(err)
		}
	}
	row := di.rows[h.ID]
	if row == nil {
		di.dict.Items = append(di.dict.Items, dict.Item{ID: h.ID, Doc: d.ID})
		row = &di.dict.Items[len(di.dict.Items)-1]
	}
	row.Title, row.State, row.SupersededBy = h.Title, ch.state, ch.by
	if err := di.dict.Save(di.dir); err != nil {
		return "", e.fail(err)
	}
	// 끝맺은 항목에 닿은 변경은 문서 이력에 남긴다 (되돌리기는 다시 set).
	if grant != nil {
		text, _ := w.ReadDoc(d)
		hist, err := w.LoadHistory(d)
		if err != nil {
			return "", e.fail(err)
		}
		n := 1
		if last := hist.Last(); last != nil {
			n = last.N + 1
		}
		note := fmt.Sprintf("item %s#%s (%s): %s → %s", d.ID, h.ID, h.Title, stateLabel(cur, curBy), stateLabel(ch.state, ch.by))
		if *o.note != "" {
			note += " · " + *o.note
		}
		ent := &wiki.Entry{N: n, Date: wiki.Today(), Kind: wiki.KindStatus, Actor: *o.by, State: wiki.StateNone, Note: note,
			Approved: *o.approved, Hash: wiki.Hash(text), Grant: grant.desc}
		if err := hist.Append(ent); err != nil {
			return "", e.fail(err)
		}
		if err := grant.done(); err != nil {
			fmt.Fprintf(e.Err, T("warning: could not update permissions: %v\n"), err)
		}
		recordFinished(e, w.Root, d, wiki.KindStatus, grant.desc, *o.by, "", fmt.Sprintf("history %d, item %s", ent.N, h.ID))
		tag += fmt.Sprintf(T(" · history %d(%s)"), ent.N, T(wiki.KindStatus))
	}
	return fmt.Sprintf("%s#%s %s: %s → %s%s", d.ID, h.ID, h.Title, stateLabel(cur, curBy), stateLabel(ch.state, ch.by), tag), ExitOK
}

// itemAddr는 대체한 곳 인자를 확인하고 주소로 돌려준다 (문서 ID 또는 문서#항목).
func itemAddr(w *wiki.Wiki, here, arg string) (string, error) {
	docID, ref := splitAddr(arg)
	nd := w.Resolve(docID, here)
	if nd == nil {
		return "", fmt.Errorf(T("%s not found"), docID)
	}
	if ref == "" {
		return wiki.Ref(nd, here), nil
	}
	di, err := loadItems(w, nd)
	if err != nil {
		return "", err
	}
	i, err := di.heading(ref)
	if err != nil {
		return "", err
	}
	if di.hs[i].ID == "" {
		return wiki.Ref(nd, here) + "#" + di.hs[i].Title, nil
	}
	return wiki.Ref(nd, here) + "#" + di.hs[i].ID, nil
}

// ---------- check ----------

// itemWarnings는 사전 항목 줄과 문서 제목이 어긋난 곳 (save를 멈추지 않는다).
func itemWarnings(w *wiki.Wiki) []string {
	var out []string
	for _, s := range w.Scopes {
		f, _ := dict.Load(s.Dir)
		if f == nil {
			continue
		}
		byDoc := map[string][]dict.Item{}
		for _, it := range f.Items {
			byDoc[it.Doc] = append(byDoc[it.Doc], it)
		}
		docs := wiki.SortedKeys(byDoc)
		for _, id := range docs {
			d := s.Doc(id)
			if d == nil {
				out = append(out, fmt.Sprintf(T("%s:%s: the dictionary has items of a document that does not exist"), s.Key, id))
				continue
			}
			text, err := w.ReadDoc(d)
			if err != nil {
				continue
			}
			hs := wiki.DocHeadings(text)
			have := map[string]bool{}
			for _, h := range hs {
				have[h.ID] = true
			}
			for _, it := range byDoc[id] {
				if !have[it.ID] && it.State != "" {
					out = append(out, fmt.Sprintf(T("%s: item %s (%s) is in the dictionary but no heading has {#%s}"), d.Path, it.ID, it.Title, it.ID))
				}
				if it.State == "superseded" && it.SupersededBy == "" {
					out = append(out, fmt.Sprintf(T("%s: item %s is superseded but does not say by what"), d.Path, it.ID))
				}
				if it.SupersededBy != "" {
					to, ref := splitAddr(it.SupersededBy)
					nd := w.Resolve(to, s.Key)
					if nd == nil {
						out = append(out, fmt.Sprintf(T("%s: item %s is superseded by %s, which does not exist"), d.Path, it.ID, it.SupersededBy))
					} else if ref != "" {
						nt, _ := w.ReadDoc(nd)
						if wiki.FindHeading(wiki.DocHeadings(nt), ref) < 0 {
							out = append(out, fmt.Sprintf(T("%s: item %s is superseded by %s, which does not exist"), d.Path, it.ID, it.SupersededBy))
						}
					}
				}
			}
		}
		// 제목에 숨김 ID가 있는데 사전에 없는 것
		for _, d := range s.Docs {
			text, err := w.ReadDoc(d)
			if err != nil || !strings.Contains(text, "{#i") {
				continue
			}
			rows := map[string]bool{}
			for _, it := range byDoc[d.ID] {
				rows[it.ID] = true
			}
			var miss []string
			for _, h := range wiki.DocHeadings(text) {
				if h.ID != "" && !rows[h.ID] {
					miss = append(miss, h.ID)
				}
			}
			if len(miss) > 0 {
				sort.Strings(miss)
				out = append(out, fmt.Sprintf(T("%s: headings with item IDs that the dictionary does not know: %s (IDs are given by llmw set <ID>#<heading>)"), d.Path, strings.Join(miss, ", ")))
			}
		}
	}
	return out
}
