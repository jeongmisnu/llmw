package app

// upgrade: llmw가 파일로 써 넣은 안내(코드 저장소 AGENTS.md의 llmw 블록, 위키 AGENTS.md)와 훅(upgrade_hooks.go)을 새 판으로 바꾼다.
// 지금 글이 llmw가 써 넣은 어느 판과 글자까지 같을 때만 바꾸고, 사용자나 다른 AI가 손댔으면 쓰지 않고 알린다.

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/jeongmisnu/llmw/internal/i18n"
	"github.com/jeongmisnu/llmw/internal/locate"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "upgrade", usage: "upgrade [--all] [--dry-run] [--show]", summary: "update the llmw text in AGENTS.md, the llmw skill and the llmw hooks to this version (never text someone edited)", run: cmdUpgrade})
}

// agentsState는 llmw가 써 넣은 글의 지금 상태.
type agentsState int

const (
	stateCurrent agentsState = iota // 이 llmw의 판과 같음
	stateOld                        // 알려진 옛 판과 같음 → 바꿔도 된다
	stateEdited                     // 어느 판과도 다름 → 손대지 않는다
	stateMissing                    // 블록이 없음
	stateBroken                     // 표시가 깨짐 (짝이 안 맞거나 블록이 둘 이상)
)

// sameText는 줄바꿈 형식과 끝 빈 줄만 맞추고 글자 그대로 비교한다.
func sameText(a, b string) bool {
	norm := func(s string) string { return strings.TrimRight(wiki.NormalizeNewlines(s), "\n") }
	return norm(a) == norm(b)
}

// findBlock은 text에서 llmw 블록(표시 포함)을 찾는다. 블록이 하나가 아니거나 표시 짝이 안 맞으면 stateBroken.
func findBlock(text string) (string, agentsState) {
	ns, ne := strings.Count(text, blockStart), strings.Count(text, blockEnd)
	if ns == 0 && ne == 0 {
		return "", stateMissing
	}
	if ns != 1 || ne != 1 {
		return "", stateBroken
	}
	i, j := strings.Index(text, blockStart), strings.Index(text, blockEnd)
	if j < i {
		return "", stateBroken
	}
	return text[i : j+len(blockEnd)], stateCurrent
}

// blockFrom은 블록 글(content의 agents-block.md 한 판)에 키를 채워 표시로 감싼다. AgentsBlock과 같은 모양.
func blockFrom(text, key string) string {
	return blockStart + "\n" + strings.ReplaceAll(text, "{{key}}", key) + blockEnd
}

// classify는 got이 current인지, 알려진 판(known) 중 하나인지, 손댄 글인지 본다.
func classify(got, current string, known []string) agentsState {
	if sameText(got, current) {
		return stateCurrent
	}
	for _, k := range known {
		if sameText(got, k) {
			return stateOld
		}
	}
	return stateEdited
}

// blockState는 코드 저장소 AGENTS.md 글의 llmw 블록 상태. keys는 블록에 들어 있을 수 있는 프로젝트 키들
// (link로 키를 바꾸는 중이면 옛 키도), 첫 키가 새 블록의 키.
func blockState(text string, keys []string) agentsState {
	got, st := findBlock(text)
	if st != stateCurrent {
		return st
	}
	var known []string
	for _, k := range keys {
		for _, v := range i18n.KnownVersions("agents-block.md") {
			known = append(known, blockFrom(v, k))
		}
	}
	return classify(got, AgentsBlock(keys[0]), known)
}

// wikiAgentsState는 위키 AGENTS.md(파일 전체)의 상태.
func wikiAgentsState(text string) agentsState {
	if strings.TrimSpace(text) == "" {
		return stateMissing
	}
	cur, _ := i18n.ContentFile("AGENTS.md")
	return classify(text, cur, i18n.KnownVersions("AGENTS.md"))
}

// replaceBlock은 text의 llmw 블록 하나를 block으로 바꾼다 (블록 밖은 그대로). findBlock이 stateCurrent일 때만 부른다.
func replaceBlock(text, block string) string {
	i, j := strings.Index(text, blockStart), strings.Index(text, blockEnd)
	return text[:i] + block + text[j+len(blockEnd):]
}

// upgradeTarget은 upgrade가 보는 파일 하나.
type upgradeTarget struct {
	label   string // 사용자에게 보이는 이름
	missing string // 글이 없을 때 할 일
	path    string
	wiki    bool // 위키 쪽 파일 (저장소 쪽이 아님)
	state   agentsState
	next    string // 바꾼 뒤 파일 전체 (stateOld일 때)
	show    string // --show가 보여 줄 새 판
}

// upgradeTargets는 지금 코드 저장소(연결돼 있으면)의 블록과 위키 AGENTS.md를 본다.
func upgradeTargets(r *locate.Result) []upgradeTarget {
	var out []upgradeTarget
	if r.Link != nil && r.Link.Key != "" {
		repo := filepath.Dir(r.Link.File)
		if abs, _ := filepath.Abs(repo); abs != r.Root {
			p := filepath.Join(repo, "AGENTS.md")
			text := readOrEmpty(p)
			t := upgradeTarget{label: filepath.Join(filepath.Base(repo), "AGENTS.md") + " " + T("(llmw block)"), path: p,
				state: blockState(text, []string{r.Link.Key}), show: AgentsBlock(r.Link.Key) + "\n",
				missing: T("Add it with `llmw link`")}
			if t.state == stateOld {
				t.next = replaceBlock(text, AgentsBlock(r.Link.Key))
			}
			out = append(out, t)
		}
	}
	p := filepath.Join(r.Root, "AGENTS.md")
	cur, _ := i18n.ContentFile("AGENTS.md")
	t := upgradeTarget{label: T("wiki AGENTS.md"), path: p, wiki: true, state: wikiAgentsState(readOrEmpty(p)), show: cur, next: cur,
		missing: T("Write the text of `llmw upgrade --show` there")}
	out = append(out, t)
	return out
}

func cmdUpgrade(e *Env) int {
	fs := newFlags(e, "upgrade")
	dry := fs.Bool("dry-run", false, "only show what would change")
	show := fs.Bool("show", false, "print the new text of each file instead (to merge an edited one by hand)")
	all := fs.Bool("all", false, "every linked repository on this computer, and their wikis")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	if *all && *show {
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("upgrade").usage))
		return ExitUsage
	}
	if *all {
		return upgradeAll(e, *dry)
	}
	r, _, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	if *show {
		for _, t := range upgradeTargets(r) {
			fmt.Fprintf(e.Out, "==> %s (%s)\n%s\n", t.label, t.path, strings.TrimRight(t.show, "\n"))
		}
		return ExitOK
	}
	code, _ := upgradeFiles(e, r, *dry, true)
	otherReposNote(e, r)
	return code
}

// upgradeFiles는 r의 코드 저장소와 (withWiki면) 위키의 글·스킬·훅을 새 판으로 쓴다. 종료 코드와 바꾼(dry면 바꿀) 개수를 돌려준다.
func upgradeFiles(e *Env, r *locate.Result, dry, withWiki bool) (code, changed int) {
	code = ExitOK
	for _, t := range upgradeTargets(r) {
		if t.wiki && !withWiki {
			continue
		}
		switch t.state {
		case stateCurrent:
			fmt.Fprintf(e.Out, T("  %s: up to date\n"), t.label)
		case stateOld:
			changed++
			if dry {
				fmt.Fprintf(e.Out, T("~ %s: old version, would update (--dry-run)\n"), t.label)
				continue
			}
			if err := store.WriteFile(t.path, []byte(t.next), 0o644); err != nil {
				return e.fail(err), changed
			}
			fmt.Fprintf(e.Out, T("~ %s: updated from an old version\n"), t.label)
		case stateEdited:
			code = ExitFail
			fmt.Fprintf(e.Out, T("! %s: edited by someone, not changed. See the new text with `llmw upgrade --show` and merge it by hand\n"), t.label)
		case stateMissing:
			code = ExitFail
			fmt.Fprintf(e.Out, T("! %s: no llmw text. %s\n"), t.label, t.missing)
		case stateBroken:
			code = ExitFail
			fmt.Fprintf(e.Out, T("! %s: the <!-- llmw --> and <!-- /llmw --> marks do not pair up, not changed. Fix them by hand\n"), t.label)
		}
	}
	for _, s := range upgradeSkillChecks(r) {
		switch s.state {
		case stateCurrent:
			fmt.Fprintf(e.Out, T("  %s: up to date\n"), s.label)
		case stateEdited:
			code = ExitFail
			fmt.Fprintf(e.Out, T("! %s: edited by someone, not changed. See the new text with `llmw guide --skill` and merge it by hand\n"), s.label)
		default: // an old version, or no file yet (linked before llmw wrote skills)
			changed++
			if dry {
				fmt.Fprintf(e.Out, T("~ %s: would write the llmw skill (--dry-run)\n"), s.label)
				continue
			}
			quiet := *e
			quiet.Out = io.Discard
			if err := setSkill(&quiet, s.repo, s.rel, true); err != nil {
				return e.fail(err), changed
			}
			fmt.Fprintf(e.Out, T("~ %s: wrote the llmw skill\n"), s.label)
		}
	}
	for _, c := range upgradeHookChecks(r) {
		if c.inWiki && !withWiki {
			continue
		}
		switch {
		case c.ok:
			fmt.Fprintf(e.Out, T("  %s: llmw hooks up to date\n"), c.label)
		case dry:
			changed++
			fmt.Fprintf(e.Out, T("~ %s: llmw hooks are an old version, would update (--dry-run)\n"), c.label)
		default:
			if err := fixHooks(e, c); err != nil {
				code = ExitFail
				fmt.Fprintf(e.Out, T("! %s: %v (not changed)\n"), c.label, err)
				continue
			}
			changed++
			fmt.Fprintf(e.Out, T("~ %s: llmw hooks updated\n"), c.label)
			if c.t.agent == "gpt" {
				fmt.Fprintln(e.Out, T("  Codex: trust this hook once in /hooks before it runs"))
			}
		}
	}
	return code, changed
}

// upgradeHookChecks는 r에서 upgrade가 볼 훅 (연결된 코드 저장소와 위키).
func upgradeHookChecks(r *locate.Result) []hookCheck {
	repo := ""
	var agents []string
	if r.Link != nil && r.Link.Key != "" {
		if d := filepath.Dir(r.Link.File); d != r.Root {
			if abs, _ := filepath.Abs(d); abs != r.Root {
				repo, agents = d, r.Link.Agents
			}
		}
	}
	return hookChecks(repo, agents, r.Root)
}

// staleAgentsNote는 llmw가 써 넣은 글이 옛 판 그대로일 때 context 끝에 붙일 한 줄. 손댄 글은 알리지 않는다.
func staleAgentsNote(r *locate.Result) string {
	for _, t := range upgradeTargets(r) {
		if t.state == stateOld {
			return C("- The llmw text in AGENTS.md is an old version: `llmw upgrade` updates it (tell the user)") + "\n"
		}
	}
	for _, s := range upgradeSkillChecks(r) {
		if s.state == stateOld || s.state == stateMissing {
			return C("- The llmw skill file (SKILL.md) is missing or an old version: `llmw upgrade` writes it (tell the user)") + "\n"
		}
	}
	for _, c := range upgradeHookChecks(r) {
		if !c.ok {
			return C("- The llmw hooks are an old version (a newer llmw adds or changes hooks): `llmw upgrade` updates them (tell the user)") + "\n"
		}
	}
	return ""
}

// linkBlock은 link가 AGENTS.md에 쓸 글. 블록이 손댄 글이거나 표시가 깨졌으면 쓰지 않는다 (err).
func linkBlock(text, key, oldKey string) (string, error) {
	keys := []string{key}
	if oldKey != "" && oldKey != key {
		keys = append(keys, oldKey)
	}
	switch blockState(text, keys) {
	case stateEdited:
		return "", errors.New(T("AGENTS.md: the llmw block was edited by someone, so it was left as is. See the new text with `llmw upgrade --show`"))
	case stateBroken:
		return "", errors.New(T("AGENTS.md: the <!-- llmw --> and <!-- /llmw --> marks do not pair up, so it was left as is. Fix them by hand"))
	case stateMissing:
		return upsertBlock(text, AgentsBlock(key)), nil
	}
	return replaceBlock(text, AgentsBlock(key)), nil
}
