// Package approval은 끝맺은 문서를 바꿔도 된다는 사용자의 허락(grant)과 그 변경 기록을 다룬다 (위키 SPEC-approval-grants).
//
// 허락은 사용자가 터미널(`llmw allow`, 확인 낱말 입력)이나 뷰어 버튼으로만 만든다. AI가 넘기는 `--approved` 글은
// 이력에 남는 설명일 뿐 허락이 아니다. 허락은 한 번(once, 쓰면 없어짐)과 지속(always, 기한까지) 두 가지이고,
// 문서 하나 또는 범위 전체에 준다.
//
// 끝맺은 문서를 바꿀 때마다 변경 기록(audit.log, 덧붙이기만)에 한 줄을 남기고, 사용자가 확인할 때까지
// context·status·뷰어 홈에 "확인 안 한 변경"으로 보인다.
package approval

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jeongmisnu/llmw/internal/store"
)

const (
	// File은 허락·요청·확인 상태 (위키 루트 기준). 저장 기록 대상이 아니다.
	File = ".llmw/approvals.json"
	// AuditFile은 끝맺은 문서 변경 기록. 한 줄에 하나, 덧붙이기만 한다.
	AuditFile = ".llmw/audit.log"

	Once   = "once"
	Always = "always"

	// DefaultFor는 지속 허락의 기본 기한.
	DefaultFor = 24 * time.Hour
)

// Now는 시각 (테스트에서 바꾼다).
var Now = time.Now

// Grant는 사용자가 준 허락 하나.
type Grant struct {
	Scope   string `json:"scope"`           // 범위 키 (common 포함)
	ID      string `json:"id,omitempty"`    // 문서 ID. 비면 범위 전체
	Kind    string `json:"kind"`            // once | always
	Created string `json:"created"`         // RFC 3339
	Until   string `json:"until,omitempty"` // RFC 3339. 비면 취소할 때까지 (always만)
	Via     string `json:"via"`             // terminal | viewer
	Note    string `json:"note,omitempty"`
}

// Request는 AI가 허락이 없어 거부된 변경. 사용자가 뷰어·`llmw allow --list`에서 본다.
type Request struct {
	Scope string `json:"scope"`
	ID    string `json:"id"`
	What  string `json:"what"` // 내용 변경·상태 변경·되돌리기·옮기기
	At    string `json:"at"`
	By    string `json:"by,omitempty"`
}

// State는 approvals.json 내용.
type State struct {
	Grants   []Grant   `json:"grants"`
	Requests []Request `json:"requests"`
	Seen     int       `json:"seen"` // 사용자가 확인한 변경 기록 줄 수
}

func path(root string) string { return filepath.Join(root, filepath.FromSlash(File)) }

// Load는 허락 상태를 읽는다. 없으면 빈 상태.
func Load(root string) (*State, error) {
	s := &State{}
	b, err := store.ReadFile(path(root))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, s); err != nil {
		return nil, fmt.Errorf("%s: %v", File, err)
	}
	return s, nil
}

// Save는 끝난 허락을 지우고 쓴다.
func (s *State) Save(root string) error {
	s.prune()
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path(root)), 0o755); err != nil {
		return err
	}
	return store.WriteFileIn(root, path(root), append(b, '\n'), 0o600)
}

func (s *State) prune() {
	now := Now()
	var keep []Grant
	for _, g := range s.Grants {
		if !g.expired(now) {
			keep = append(keep, g)
		}
	}
	s.Grants = keep
}

func (g Grant) expired(now time.Time) bool {
	if g.Until == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, g.Until)
	return err != nil || !now.Before(t)
}

// Find는 scope의 id 문서에 맞는 허락의 자리 (문서 허락을 범위 허락보다 먼저). 없으면 -1.
func (s *State) Find(scope, id string) int {
	now := Now()
	best := -1
	for i, g := range s.Grants {
		if g.Scope != scope || g.expired(now) || (g.ID != "" && g.ID != id) {
			continue
		}
		if best < 0 || (g.ID != "" && s.Grants[best].ID == "") {
			best = i
		}
	}
	return best
}

// Use는 허락 i를 쓴다: 한 번 허락이면 없앤다. 돌려주는 글은 이력·기록에 남길 설명.
func (s *State) Use(i int) string {
	g := s.Grants[i]
	if g.Kind == Once {
		s.Grants = append(s.Grants[:i], s.Grants[i+1:]...)
	}
	return g.Describe()
}

// Describe는 허락을 한 줄로 (이력·기록용).
func (g Grant) Describe() string {
	d := g.Kind + " " + g.Via + " " + g.Created
	if g.ID == "" {
		d += " scope"
	}
	if g.Until != "" {
		d += " until " + g.Until
	}
	return d
}

// Add는 허락을 더한다. 같은 대상의 옛 허락은 바꾼다.
func (s *State) Add(g Grant) {
	if g.Created == "" {
		g.Created = Now().Format(time.RFC3339)
	}
	var keep []Grant
	for _, o := range s.Grants {
		if o.Scope != g.Scope || o.ID != g.ID {
			keep = append(keep, o)
		}
	}
	s.Grants = append(keep, g)
	var reqs []Request
	for _, r := range s.Requests {
		if r.Scope != g.Scope || (g.ID != "" && r.ID != g.ID) {
			reqs = append(reqs, r)
		}
	}
	s.Requests = reqs
}

// Revoke는 대상의 허락을 없앤다. 없앤 수.
func (s *State) Revoke(scope, id string) int {
	var keep []Grant
	n := 0
	for _, g := range s.Grants {
		if g.Scope == scope && g.ID == id {
			n++
			continue
		}
		keep = append(keep, g)
	}
	s.Grants = keep
	return n
}

// Ask는 허락 요청을 남긴다 (같은 문서의 옛 요청은 바꾼다).
func (s *State) Ask(r Request) {
	if r.At == "" {
		r.At = Now().Format(time.RFC3339)
	}
	var keep []Request
	for _, o := range s.Requests {
		if o.Scope != r.Scope || o.ID != r.ID {
			keep = append(keep, o)
		}
	}
	s.Requests = append(keep, r)
}

// Code는 사용자가 터미널에서 칠 확인 낱말 (헷갈리는 글자 뺀 대문자 4자).
func Code() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	var b strings.Builder
	for i := 0; i < 4; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			n = big.NewInt(int64(time.Now().UnixNano() % int64(len(letters))))
		}
		b.WriteByte(letters[n.Int64()])
	}
	return b.String()
}

// ---------- 변경 기록 ----------

// Change는 변경 기록 한 줄.
type Change struct {
	At, Ref, Kind, Grant, By, Before, Note string
}

func clean(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\t", " ")), " ")
}

// Record는 끝맺은 문서 변경을 기록에 덧붙인다.
func Record(root string, c Change) error {
	if c.At == "" {
		c.At = Now().Format(time.RFC3339)
	}
	p := filepath.Join(root, filepath.FromSlash(AuditFile))
	if err := store.Inside(root, p); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	line := strings.Join([]string{clean(c.At), clean(c.Ref), clean(c.Kind), clean(c.Grant), clean(c.By), clean(c.Before), clean(c.Note)}, "\t") + "\n"
	_, err = f.WriteString(line)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// Changes는 변경 기록 전체 (오래된 것부터).
func Changes(root string) ([]Change, error) {
	f, err := os.Open(filepath.Join(root, filepath.FromSlash(AuditFile)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Change
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) < 7 {
			continue
		}
		out = append(out, Change{p[0], p[1], p[2], p[3], p[4], p[5], p[6]})
	}
	return out, sc.Err()
}

// Unseen은 사용자가 아직 확인하지 않은 변경.
func Unseen(root string) ([]Change, error) {
	all, err := Changes(root)
	if err != nil {
		return nil, err
	}
	s, err := Load(root)
	if err != nil {
		return nil, err
	}
	if s.Seen >= len(all) {
		return nil, nil
	}
	if s.Seen < 0 {
		s.Seen = 0
	}
	return all[s.Seen:], nil
}
