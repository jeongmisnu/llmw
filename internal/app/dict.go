package app

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jeongmisnu/llmw/internal/dict"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 검색 사전 (위키 SPEC-search-dictionary): 범위마다 <범위 폴더>/.llmw/dict.json, llmw만 읽고 쓴다.

func init() {
	register(command{name: "dict", usage: "dict [<word>] | dict add <word> <same word>... [--item ID]... [--force]", summary: "the search dictionary: same words that find also searches for", v1: true, run: cmdDict})
}

// dictOff는 사전 없이 찾기 (켬/끔 비교 측정용). LLMW_DICT_OFF=1.
func dictOff() bool { return os.Getenv("LLMW_DICT_OFF") == "1" }

// scopeDicts는 찾는 범위의 사전들을 공통 먼저, 현재 프로젝트를 마지막에 돌려준다 (뒤가 같은 낱말을 덮는다).
// 읽지 못한 사전은 건너뛰고, 손으로 고친 사전도 내용은 쓴다 (save가 따로 멈춘다).
func scopeDicts(w *wiki.Wiki, scopes []*wiki.Scope, here string) []*dict.File {
	var common, others, last []*dict.File
	for _, s := range scopes {
		f, err := dict.Load(s.Dir)
		if f == nil || (err != nil && !errors.Is(err, dict.ErrEdited)) {
			continue
		}
		switch s.Key {
		case wiki.Common:
			common = append(common, f)
		case here:
			last = append(last, f)
		default:
			others = append(others, f)
		}
	}
	return append(append(common, others...), last...)
}

// dictWarnings는 손으로 고쳤거나 읽을 수 없는 사전 (save를 멈춘다).
func dictWarnings(w *wiki.Wiki) []string {
	var out []string
	for _, s := range w.Scopes {
		if _, err := dict.Load(s.Dir); err != nil {
			rel := dict.RelPath
			if s.Key != wiki.Common {
				rel = "projects/" + s.Key + "/" + dict.RelPath
			}
			if errors.Is(err, dict.ErrEdited) {
				out = append(out, fmt.Sprintf(T("%s: dictionary edited outside llmw. Restore it, or redo the change with llmw dict add"), rel))
			} else {
				out = append(out, fmt.Sprintf(T("%s: dictionary unreadable: %v"), rel, err))
			}
		}
	}
	return out
}

func cmdDict(e *Env) int {
	if len(e.Args) > 0 && e.Args[0] == "add" {
		return cmdDictAdd(e)
	}
	fs := newFlags(e, "dict")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	want := strings.ToLower(strings.Join(args, " "))
	shown := 0
	for _, s := range findScopes(w, r.Key, false) {
		f, err := dict.Load(s.Dir)
		if f == nil {
			return e.fail(err)
		}
		for _, wd := range f.Words {
			line := wd.Term
			if len(wd.Same) > 0 {
				line += " = " + strings.Join(wd.Same, ", ")
			}
			if len(wd.Items) > 0 {
				line += " → " + strings.Join(wd.Items, ", ")
			}
			if want != "" && !strings.Contains(strings.ToLower(line), want) {
				continue
			}
			fmt.Fprintf(e.Out, "%s: %s\n", s.Key, line)
			shown++
		}
		for _, it := range f.Items {
			line := fmt.Sprintf("%s %s [%s]", it.Addr(), it.Title, it.State)
			if it.SupersededBy != "" {
				line += " → " + it.SupersededBy
			}
			if len(it.Same) > 0 {
				line += " = " + strings.Join(it.Same, ", ")
			}
			if want != "" && !strings.Contains(strings.ToLower(line), want) {
				continue
			}
			fmt.Fprintf(e.Out, "%s: %s\n", s.Key, line)
			shown++
		}
	}
	if shown == 0 {
		fmt.Fprintln(e.Out, T("no dictionary entries. Add one: llmw dict add <word> <same word>..."))
	}
	return ExitOK
}

func cmdDictAdd(e *Env) int {
	fs := newFlags(e, "dict add")
	var items multiFlag
	fs.Var(&items, "item", "item ID the word stands for (power.* matches the start); repeatable")
	force := fs.Bool("force", false, "add even when a same word breaks a dictionary rule (llmw guide dict)")
	args, err := parse(fs, e.Args[1:])
	if err != nil {
		return ExitUsage
	}
	if len(args) < 1 || (len(args) < 2 && len(items) == 0) {
		fmt.Fprintln(e.Err, T("usage: llmw dict add <word> <same word>... [--item ID]..."))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	s := w.Scope(r.Key)
	if s == nil {
		return e.fail(fmt.Errorf(T("no project '%s' (%s). See `llmw project list`"), r.Key, r.KeyFrom))
	}
	f, err := dict.Load(s.Dir)
	if err != nil {
		return e.fail(err)
	}
	// 사전 작성 규칙 (위키 SPEC-dict-rules): 무엇에나 맞는 말은 엉뚱한 문서를 건네게 한다
	if probs := dictRuleProblems(w, findScopes(w, r.Key, false), f, args[0], args[1:]); len(probs) > 0 {
		p := e.paint(e.Err)
		for _, pr := range probs {
			fmt.Fprintln(e.Err, p.Label(T("warning: ")+pr, p.Yellow))
		}
		if !*force {
			fmt.Fprintln(e.Err, T("nothing added. Rules: llmw guide dict. To add anyway: --force"))
			return ExitFail
		}
	}
	changed, err := f.Add(args[0], args[1:], items)
	if err != nil {
		return e.fail(err)
	}
	if !changed {
		fmt.Fprintln(e.Out, T("dict: already there, nothing changed"))
		return ExitOK
	}
	if err := f.Save(s.Dir); err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("dict (%s): %s = %s. Run llmw save to keep it\n"), r.Key, args[0], strings.Join(append(append([]string{}, args[1:]...), items...), ", "))
	// 넣은 뒤 확인 (규칙 7): 같은 말로 물으면 어느 문서가 1위로 나오는지
	for _, same := range args[1:] {
		hits := promptRelated(w, r.Key, same)
		if len(hits) == 0 {
			fmt.Fprintf(e.Out, T("  check: \"%s\" hands no document. If a plan uses this word, try a narrower word in the documents\n"), same)
			continue
		}
		d := hits[0].Doc
		fmt.Fprintf(e.Out, T("  check: \"%s\" now finds %s first (%s). If that is not the plan you meant, pick a narrower word from that plan's title\n"), same, wiki.Ref(d, r.Key), d.Title)
	}
	return ExitOK
}

// dictRuleProblems는 같은 말이 사전 작성 규칙에 걸리는지 보고 사용자에게 보일 글로 돌려준다 (dict.Check).
func dictRuleProblems(w *wiki.Wiki, scopes []*wiki.Scope, f *dict.File, term string, same []string) []string {
	var texts []string
	for _, sc := range scopes {
		for _, d := range sc.Docs {
			if b, err := w.Body(d); err == nil {
				texts = append(texts, strings.ToLower(d.Title+" "+d.Summary+"\n"+b))
			}
		}
	}
	have := 0
	for _, wd := range f.Words {
		if strings.EqualFold(wd.Term, term) {
			have = len(wd.Same)
		}
	}
	var out []string
	for _, p := range dict.Check(texts, term, have, same) {
		switch p.Kind {
		case dict.ProblemShort:
			out = append(out, fmt.Sprintf(T("\"%s\" is one letter: it matches almost anything"), p.Word))
		case dict.ProblemStop:
			out = append(out, fmt.Sprintf(T("\"%s\" is a work or talk word (like merge, test, how): it says nothing about a plan"), p.Word))
		case dict.ProblemCommon:
			out = append(out, fmt.Sprintf(T("\"%s\" is in %d of %d documents: too common to point to one plan"), p.Word, p.N, p.Total))
		case dict.ProblemMany:
			out = append(out, fmt.Sprintf(T("\"%s\" would have more than %d same words: split it into narrower terms"), p.Word, dict.SameMax))
		}
	}
	return out
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }
