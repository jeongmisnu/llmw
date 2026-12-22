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
	register(command{name: "dict", usage: "dict [<word>] | dict candidates | dict add <word> <same word>... [--item ID]...", summary: "the search dictionary: same words that find also searches for", v1: true, run: cmdDict})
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
	if len(e.Args) > 0 && e.Args[0] == "candidates" {
		return cmdDictCandidates(e)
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
	return ExitOK
}

type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }
