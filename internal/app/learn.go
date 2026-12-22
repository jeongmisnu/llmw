package app

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"github.com/jeongmisnu/llmw/internal/learn"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 사전 후보 모으기 (위키 SPEC-search-dictionary): find와 show·path가 빗나간 검색어와 그 뒤에 연 문서를 적는다.

// learnOff는 후보를 모으지 않을 때: LLMW_DICT_LEARN=0, 사전 끄고 재는 중, savings의 재현 검색.
func (e *Env) learnOff() bool {
	return e.replay || os.Getenv("LLMW_DICT_LEARN") == "0" || dictOff()
}

// learnKey는 같은 세션의 검색과 열기를 잇는 열쇠. 도구가 세션 ID를 주지 않으면 작업 폴더로 가른다.
func (e *Env) learnKey() string {
	s := e.cwd() + "\x00" + e.Global.Project
	for _, k := range []string{"CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID", "GEMINI_SESSION_ID"} {
		s += "\x00" + os.Getenv(k)
	}
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:6])
}

func (e *Env) learnFound(w *wiki.Wiki, terms []string, docs []*wiki.Doc) {
	if !e.learnOff() {
		learn.Found(w, e.learnKey(), terms, docs)
	}
}

func (e *Env) learnOpened(w *wiki.Wiki, d *wiki.Doc) {
	if !e.learnOff() {
		learn.Opened(w, e.learnKey(), d)
	}
}

// cmdDictCandidates는 확인을 기다리는 후보를 보여 준다. 더하고 버리는 건 뷰어에서 사용자가 한다.
func cmdDictCandidates(e *Env) int {
	if len(e.Args) != 1 {
		fmt.Fprintln(e.Err, T("usage: llmw dict candidates"))
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	cs := learn.Candidates(w)
	if len(cs) == 0 {
		fmt.Fprintln(e.Out, T("no dictionary candidates"))
		return ExitOK
	}
	for _, c := range cs {
		line := fmt.Sprintf("%s → %s %s", c.Word, wiki.Ref(c.Doc, r.Key), c.Doc.Title)
		if c.Used > 0 {
			line += fmt.Sprintf(T(" (found with: %s)"), strings.Join(c.Terms[:c.Used], ", "))
		}
		fmt.Fprintf(e.Out, "%s ×%d\n", line, c.Count)
	}
	fmt.Fprintln(e.Out, T("The user adds or discards them in the viewer: llmw serve --open, then /dict"))
	return ExitOK
}
