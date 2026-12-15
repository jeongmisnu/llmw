package app

// 끝맺은 문서 변경 허락 (위키 SPEC-approval-grants). 허락은 사용자만 만든다: 터미널에서 확인 낱말을 치거나
// 뷰어 버튼을 누른다. AI가 넘기는 --approved 글은 이력에 남는 설명일 뿐 허락이 아니다.

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jeongmisnu/llmw/internal/approval"
	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/term"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

func init() {
	register(command{name: "allow", usage: "allow <ID> [--always [--for 24h|7d|forever]] | allow --all -p <key> --always | allow --list | allow <ID> --revoke",
		summary: "the user allows changing a finished document (typed in a terminal)", run: cmdAllow})
	register(command{name: "changes", usage: "changes [--all] [--seen]",
		summary: "changes to finished documents the user has not looked at yet", run: cmdChanges})
}

// askUser는 사용자의 터미널에서 한 줄을 묻는다. 입력과 오류 출력이 모두 터미널일 때만 묻고, 아니면 ok=false.
// AI 도구가 돌리는 명령(터미널 없음, 입력이 파이프)은 묻지 못하므로 허락을 만들 수 없다. 시험에서 바꾼다.
var askUser = func(e *Env, prompt string) (answer string, ok bool) {
	if !term.IsTerminal(os.Stdin) || !term.IsTerminal(os.Stderr) {
		return "", false
	}
	fmt.Fprint(os.Stderr, prompt)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" {
		return "", true
	}
	return strings.TrimSpace(line), true
}

// confirmByCode는 확인 낱말을 보여 주고 사용자가 그대로 치면 true. 터미널이 아니면 ok=false.
func confirmByCode(e *Env, question string) (yes, ok bool) {
	code := approval.Code()
	ans, ok := askUser(e, fmt.Sprintf(T("%s\nType %s to allow (anything else cancels): "), question, code))
	if !ok {
		return false, false
	}
	return strings.EqualFold(ans, code), true
}

// grantUse는 이번 변경에 쓴 허락.
type grantUse struct {
	root string
	st   *approval.State
	idx  int // st.Grants 자리. -1이면 이번에 터미널에서 바로 받은 한 번 허락
	desc string
}

// done은 변경이 끝난 뒤 부른다: 한 번 허락이면 없앤다.
func (g *grantUse) done() error {
	if g == nil || g.idx < 0 {
		return nil
	}
	g.st.Use(g.idx)
	return g.st.Save(g.root)
}

// hasGrant는 d를 바꿀 허락이 이미 있는지 (묻지 않는다).
func hasGrant(root string, d *wiki.Doc) bool {
	st, err := approval.Load(root)
	return err == nil && st.Find(d.Scope, d.ID) >= 0
}

// needGrant는 끝맺은 문서 d를 바꿀 허락을 찾는다. 없으면 사용자의 터미널이면 그 자리에서 묻고,
// 아니면 허락 요청을 남기고 거부한다 (종료 코드 4).
func needGrant(e *Env, root string, d *wiki.Doc, what string) (*grantUse, int) {
	st, err := approval.Load(root)
	if err != nil {
		return nil, e.fail(err)
	}
	if i := st.Find(d.Scope, d.ID); i >= 0 {
		return &grantUse{root: root, st: st, idx: i, desc: st.Grants[i].Describe()}, ExitOK
	}
	ref := d.Scope + ":" + d.ID
	yes, interactive := confirmByCode(e, fmt.Sprintf(T("%s is %s (a finished document). This is a %s."), ref, d.Status, what))
	if yes {
		g := approval.Grant{Scope: d.Scope, ID: d.ID, Kind: approval.Once, Via: "terminal", Created: approval.Now().Format(time.RFC3339)}
		return &grantUse{root: root, st: st, idx: -1, desc: g.Describe()}, ExitOK
	}
	if interactive {
		fmt.Fprintln(e.Err, T("cancelled: nothing was changed"))
		return nil, ExitNeedsApproval
	}
	st.Ask(approval.Request{Scope: d.Scope, ID: d.ID, What: what})
	if err := st.Save(root); err != nil {
		return nil, e.fail(err)
	}
	fmt.Fprintf(e.Err, T("refused: %s is %s (a finished document). A %s needs the user's own permission, and --approved text alone is not permission.\n")+
		T("Ask the user first. If they agree, they run `llmw allow %s` in their own terminal. Then run this again.\n"),
		ref, d.Status, what, ref)
	return nil, ExitNeedsApproval
}

// smallEdit은 허락 없이 표기 수정(보류)으로 받아 줄 만큼 작은 본문 변경인지: 앞뒤 같은 부분을 빼고
// 남은 옛 글·새 글이 각각 8자 이하이고 줄바꿈이 없다. 그보다 크면 내용 변경으로 보고 허락을 요구한다.
func smallEdit(old, new_ string) bool {
	a, b := []rune(old), []rune(new_)
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	const max = 8
	return len(a) <= max && len(b) <= max && !strings.ContainsAny(string(a)+string(b), "\r\n")
}

// recordFinished는 끝맺은 문서 변경을 변경 기록에 남기고, 바꾸기 전 내용을 스냅샷으로 넣고, 경고를 낸다.
// 돌려주는 값은 스냅샷 해시 (이력 before 줄).
func snapshotDoc(root, before string) string {
	h, err := (&store.Store{Root: root}).Put([]byte(before))
	if err != nil {
		return ""
	}
	return h
}

func recordFinished(e *Env, root string, d *wiki.Doc, kind, grant, by, before, note string) {
	if grant == "" {
		grant = "-"
	}
	ref := d.Scope + ":" + d.ID
	if err := approval.Record(root, approval.Change{Ref: ref, Kind: kind, Grant: grant, By: by, Before: before, Note: note}); err != nil {
		fmt.Fprintf(e.Err, T("warning: could not write the change log: %v\n"), err)
	}
	p := e.paint(e.Err)
	fmt.Fprint(e.Err, p.Label(fmt.Sprintf(T("warning: finished document %s was changed (%s). Tell the user; they review it with llmw changes\n"), ref, T(kind)), p.Yellow))
}

// unseenNote는 사용자가 아직 보지 않은 끝맺은 문서 변경을 한 줄로 (없으면 "").
func unseenNote(root string) string {
	ch, err := approval.Unseen(root)
	if err != nil || len(ch) == 0 {
		return ""
	}
	var refs []string
	seen := map[string]bool{}
	for _, c := range ch {
		if !seen[c.Ref] {
			seen[c.Ref] = true
			refs = append(refs, c.Ref)
		}
	}
	if len(refs) > 5 {
		refs = append(refs[:5], "…")
	}
	return fmt.Sprintf(T("%d change(s) to finished documents the user has not reviewed yet (%s). Tell the user; they run llmw changes"), len(ch), strings.Join(refs, ", "))
}

// updateApprovals는 위키 쓰기 잠금을 잡고 허락 상태를 다시 읽어 fn으로 바꾼 뒤 쓴다.
// allow·changes는 사용자의 입력을 기다리므로 그동안은 잠금을 잡지 않고, 쓸 때만 잡는다.
func updateApprovals(e *Env, root string, fn func(*approval.State)) error {
	if e.lock == nil || e.lock.held == nil {
		l, err := store.LockWiki(root, func() { fmt.Fprintln(e.Err, T("waiting: another llmw is writing to this wiki")) })
		if err != nil {
			return err
		}
		defer l.Unlock()
	}
	st, err := approval.Load(root)
	if err != nil {
		return err
	}
	fn(st)
	return st.Save(root)
}

// ---------- allow ----------

func parseFor(s string) (time.Duration, bool, error) {
	switch s {
	case "", "default":
		return approval.DefaultFor, false, nil
	case "forever", "0":
		return 0, true, nil
	}
	if strings.HasSuffix(s, "d") {
		var n int
		if _, err := fmt.Sscanf(s, "%dd", &n); err == nil && n > 0 {
			return time.Duration(n) * 24 * time.Hour, false, nil
		}
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, false, fmt.Errorf(T("--for: use a length like 30m, 24h, 7d or forever"))
	}
	return d, false, nil
}

func cmdAllow(e *Env) int {
	fs := newFlags(e, "allow")
	always := fs.Bool("always", false, "keep allowing until it ends (see --for), not just once")
	forS := fs.String("for", "", "how long --always lasts: 30m, 24h (default), 7d, forever")
	all := fs.Bool("all", false, "every finished document in the scope (-p)")
	list := fs.Bool("list", false, "show permissions and requests")
	revoke := fs.Bool("revoke", false, "take a permission back")
	note := fs.String("note", "", "a word from the user, kept with the permission")
	args, err := parse(fs, e.Args)
	if err != nil {
		return ExitUsage
	}
	r, w, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	st, err := approval.Load(r.Root)
	if err != nil {
		return e.fail(err)
	}
	if *list {
		if len(st.Grants) == 0 && len(st.Requests) == 0 {
			fmt.Fprintln(e.Out, T("no permissions and no requests"))
			return ExitOK
		}
		for _, g := range st.Grants {
			target := g.Scope + ":" + g.ID
			if g.ID == "" {
				target = fmt.Sprintf(T("all of %s"), g.Scope)
			}
			until := T("until used")
			if g.Kind == approval.Always {
				until = T("until revoked")
				if g.Until != "" {
					until = T("until ") + g.Until
				}
			}
			fmt.Fprintf(e.Out, T("allowed  %s  %s (%s)\n"), target, T(g.Kind), until)
		}
		for _, q := range st.Requests {
			fmt.Fprintf(e.Out, T("asked    %s:%s  %s · %s — llmw allow %s:%s\n"), q.Scope, q.ID, q.What, q.At, q.Scope, q.ID)
		}
		return ExitOK
	}
	var scope, id, label string
	switch {
	case *all && len(args) == 0:
		scope, label = r.Key, fmt.Sprintf(T("every finished document in %s"), r.Key)
	case !*all && len(args) == 1:
		d := w.Resolve(args[0], r.Key)
		if d == nil {
			return e.fail(fmt.Errorf(T("%s not found (scope: %s). Search with llmw find"), args[0], r.Key))
		}
		scope, id, label = d.Scope, d.ID, d.Scope+":"+d.ID
	default:
		fmt.Fprintln(e.Err, T("usage: llmw ")+T(lookup("allow").usage))
		return ExitUsage
	}
	if *revoke {
		n := 0
		if err := updateApprovals(e, r.Root, func(st *approval.State) { n = st.Revoke(scope, id) }); err != nil {
			return e.fail(err)
		}
		fmt.Fprintf(e.Out, T("%s: %d permission(s) taken back\n"), label, n)
		return ExitOK
	}
	if *all && !*always {
		return e.fail(fmt.Errorf(T("--all needs --always")))
	}
	g := approval.Grant{Scope: scope, ID: id, Kind: approval.Once, Via: "terminal", Note: *note, Created: approval.Now().Format(time.RFC3339)}
	what := T("once (the next change only)")
	if *always {
		dur, forever, err := parseFor(*forS)
		if err != nil {
			return e.fail(err)
		}
		g.Kind = approval.Always
		what = T("until revoked")
		if !forever {
			g.Until = approval.Now().Add(dur).Format(time.RFC3339)
			what = T("until ") + g.Until
		}
	}
	yes, ok := confirmByCode(e, fmt.Sprintf(T("Allow AI to change %s, %s?"), label, what))
	if !ok {
		fmt.Fprintln(e.Err, T("refused: llmw allow must be typed by the user in their own terminal (no AI tool can give permission)"))
		return ExitNeedsApproval
	}
	if !yes {
		fmt.Fprintln(e.Err, T("cancelled: nothing was changed"))
		return ExitNeedsApproval
	}
	if err := updateApprovals(e, r.Root, func(st *approval.State) { st.Add(g) }); err != nil {
		return e.fail(err)
	}
	fmt.Fprintf(e.Out, T("allowed: %s, %s\n"), label, what)
	return ExitOK
}

// ---------- changes ----------

func cmdChanges(e *Env) int {
	fs := newFlags(e, "changes")
	all := fs.Bool("all", false, "every recorded change, not only the unreviewed ones")
	seenF := fs.Bool("seen", false, "the user has reviewed them (typed in a terminal)")
	if _, err := parse(fs, e.Args); err != nil {
		return ExitUsage
	}
	r, _, err := e.open()
	if err != nil {
		return e.fail(err)
	}
	everything, err := approval.Changes(r.Root)
	if err != nil {
		return e.fail(err)
	}
	unseen, err := approval.Unseen(r.Root)
	if err != nil {
		return e.fail(err)
	}
	if *seenF {
		if len(unseen) == 0 {
			fmt.Fprintln(e.Out, T("nothing to review"))
			return ExitOK
		}
		yes, ok := confirmByCode(e, fmt.Sprintf(T("Mark %d change(s) to finished documents as reviewed?"), len(unseen)))
		if !ok {
			fmt.Fprintln(e.Err, T("refused: only the user can mark changes as reviewed, in their own terminal"))
			return ExitNeedsApproval
		}
		if !yes {
			fmt.Fprintln(e.Err, T("cancelled: nothing was changed"))
			return ExitNeedsApproval
		}
		if err := updateApprovals(e, r.Root, func(st *approval.State) { st.Seen = len(everything) }); err != nil {
			return e.fail(err)
		}
		fmt.Fprintf(e.Out, T("%d change(s) marked as reviewed\n"), len(unseen))
		return ExitOK
	}
	show := unseen
	if *all {
		show = everything
	}
	if len(show) == 0 {
		fmt.Fprintln(e.Out, T("no unreviewed changes to finished documents"))
		return ExitOK
	}
	for _, c := range show {
		line := fmt.Sprintf("%s  %s  %s  %s", c.At, c.Ref, T(c.Kind), c.By)
		if c.Grant != "-" && c.Grant != "" {
			line += T("  permission: ") + c.Grant
		}
		if c.Note != "" {
			line += " — " + c.Note
		}
		fmt.Fprintln(e.Out, line)
	}
	if !*all {
		fmt.Fprintln(e.Out, T("(see each with llmw history <ID>, undo with llmw revert <ID> <number>; mark as reviewed with llmw changes --seen)"))
	}
	return ExitOK
}
