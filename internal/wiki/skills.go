package wiki

// 문서별 스킬: 범위마다 스킬 ID를 등록해 두고, 문서는 그 ID를 적는다.
//
//	projects/<키>/PROJECT.md 머리말   skill.ui: frontend-design
//	                                  skill.review: [code-review, security-review]
//	.llmw/config (공용 문서와 모든 프로젝트) skill.<ID>: <스킬 이름>
//	문서 머리말                       skill: ui        또는  skill: [ui, review]
//
// 프로젝트 등록이 같은 ID의 공용 등록보다 먼저다. 스킬 이름은 AI 도구의 스킬 이름 그대로다.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jeongmisnu/llmw/internal/store"
)

const (
	SkillField  = "skill"  // 문서 머리말 키
	SkillPrefix = "skill." // 등록 키 머리
)

// registry는 Meta에서 skill.<ID> 등록을 뽑는다.
func registry(m Meta) map[string][]string {
	out := map[string][]string{}
	for k, v := range m {
		if id, ok := strings.CutPrefix(k, SkillPrefix); ok && id != "" {
			out[id] = v.Items()
		}
	}
	return out
}

// commonSkills는 .llmw/config의 skill.<ID> 줄이다.
func (w *Wiki) commonSkills() map[string][]string {
	if w.commonReg == nil {
		w.commonReg = map[string][]string{}
		if b, err := store.ReadFile(filepath.Join(w.Root, ".llmw", "config")); err == nil {
			m, _ := ParseFrontMatter("---\n" + NormalizeNewlines(string(b)) + "\n---\n")
			w.commonReg = registry(m)
		}
	}
	return w.commonReg
}

// Skills는 범위에서 쓸 수 있는 스킬 등록 (ID → 스킬 이름들). 프로젝트 등록이 공용을 덮는다.
func (w *Wiki) Skills(scope string) map[string][]string {
	out := map[string][]string{}
	for id, v := range w.commonSkills() {
		out[id] = v
	}
	if s := w.byKey[scope]; s != nil && scope != Common {
		for id, v := range registry(s.Meta) {
			out[id] = v
		}
	}
	return out
}

// DocSkills는 문서에 적힌 스킬 ID를 스킬 이름으로 바꾼다. 등록되지 않은 ID는 unknown에 담는다.
func (w *Wiki) DocSkills(d *Doc) (names, unknown []string) {
	ids := d.Meta[SkillField].Items()
	if len(ids) == 0 {
		return nil, nil
	}
	reg := w.Skills(d.Scope)
	seen := map[string]bool{}
	for _, id := range ids {
		v, ok := reg[id]
		if !ok || len(v) == 0 {
			unknown = append(unknown, id)
			continue
		}
		for _, n := range v {
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}
	return names, unknown
}

// SkillNote는 출력에 붙이는 짧은 꼬리표. 스킬이 없으면 빈 문자열.
func (w *Wiki) SkillNote(d *Doc) string {
	names, _ := w.DocSkills(d)
	if len(names) == 0 {
		return ""
	}
	return " (skill: " + strings.Join(names, ", ") + ")"
}

// HasSkills는 위키에 스킬을 지정한 문서가 하나라도 있는지.
func (w *Wiki) HasSkills() bool {
	for _, s := range w.Scopes {
		for _, d := range s.Docs {
			if !d.Meta[SkillField].Empty() {
				return true
			}
		}
	}
	return false
}

// SkillWarnings는 등록되지 않은 스킬 ID와 비어 있는 등록이다. save를 멈추지 않는다.
func (w *Wiki) SkillWarnings() []string {
	var out []string
	for _, s := range w.Scopes {
		reg := w.Skills(s.Key)
		ids := make([]string, 0, len(reg))
		for id := range reg {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, d := range s.Docs {
			if HiddenStatus[d.Status] {
				continue
			}
			if _, unknown := w.DocSkills(d); len(unknown) > 0 {
				where := "projects/" + s.Key + "/PROJECT.md"
				if s.Key == Common {
					where = ".llmw/config"
				}
				out = append(out, fmt.Sprintf(T("%s: unknown skill ID %s → register it in %s as skill.<ID>: <skill name> (registered: %s)"),
					d.Path, strings.Join(unknown, ", "), where, orNone(ids)))
			}
		}
	}
	return out
}

func orNone(ids []string) string {
	if len(ids) == 0 {
		return "-"
	}
	return strings.Join(ids, ", ")
}
