package app

// upgrade가 훅도 새 판으로 맞춘다: llmw를 업데이트해도 이미 연결한 저장소의 훅 설정은 그대로라,
// 새로 생긴 훅(예: 메모리 알림)이나 바뀐 훅 명령이 들어가지 않는다 (SPEC-agents-upgrade "훅").
// 훅 항목은 llmw가 표시(marker)로 알아보는 llmw 것만 바꾸고, 다른 훅과 설정은 그대로 둔다.

import (
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
)

// hookCheck는 저장소 하나의 도구 하나에 대한 llmw 훅 상태.
type hookCheck struct {
	repo   string
	t      hookTarget
	inWiki bool
	label  string
	ok     bool // 이 llmw가 쓰는 훅이 모두 있고 같다
}

// hasLLMWHook은 도구 설정 파일에 llmw 훅이 하나라도 있는지.
func hasLLMWHook(repo string, t hookTarget) bool {
	raw := readOrEmpty(filepath.Join(repo, filepath.FromSlash(t.file)))
	for _, k := range hookKinds {
		if strings.Contains(raw, k.marker) {
			return true
		}
	}
	return strings.Contains(raw, "context --hook") // 옛 판 표시
}

// hooksCurrent는 t의 llmw 훅이 이 llmw가 쓰는 것과 모두 같은지 본다. 빠진 훅이나 옛 명령이 있으면 false.
func hooksCurrent(repo string, t hookTarget, inWiki bool) bool {
	raw := readOrEmpty(filepath.Join(repo, filepath.FromSlash(t.file)))
	settings := map[string]any{}
	if strings.TrimSpace(raw) == "" || json.Unmarshal([]byte(raw), &settings) != nil {
		return false
	}
	hooks, _ := settings["hooks"].(map[string]any)
	for _, k := range hookKinds {
		want := hookEntry(t, k, inWiki)
		groups, _ := hooks[k.event(t)].([]any)
		found := false
		for _, gr := range groups {
			m, _ := gr.(map[string]any)
			gm, _ := m["matcher"].(string)
			hs, _ := m["hooks"].([]any)
			for _, h := range hs {
				hm, _ := h.(map[string]any)
				c, _ := hm["command"].(string)
				if !strings.Contains(c, k.marker) {
					continue
				}
				if !sameJSON(hm, want) || gm != k.match(t) || found {
					return false // 옛 명령, 옛 matcher, 겹친 항목
				}
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// hookChecks는 upgrade가 볼 훅: 연결된 코드 저장소는 .llmw-link의 agents와 이미 llmw 훅이 있는 도구,
// 위키 저장소는 이미 llmw 훅이 있는 도구 (llmw init --hooks를 쓴 위키만).
func hookChecks(repo string, agents []string, wikiRoot string) []hookCheck {
	var out []hookCheck
	add := func(dir string, inWiki bool, names []string, prefix string) {
		for _, t := range hookTargets {
			want := hasLLMWHook(dir, t)
			for _, a := range names {
				if tt := targetFor(strings.ToLower(a)); tt != nil && tt.agent == t.agent {
					want = true
				}
			}
			if want {
				out = append(out, hookCheck{repo: dir, t: t, inWiki: inWiki, label: prefix + t.file, ok: hooksCurrent(dir, t, inWiki)})
			}
		}
	}
	if repo != "" {
		add(repo, false, agents, filepath.Base(repo)+"/")
	}
	add(wikiRoot, true, nil, T("wiki")+" ")
	return out
}

// fixHooks는 훅을 이 llmw의 판으로 쓴다 (setHooks와 같다). 파일마다 출력은 호출한 쪽이 한 줄로 한다.
func fixHooks(e *Env, c hookCheck) error {
	quiet := *e
	quiet.Out = io.Discard
	quiet.wrote = nil
	return setHooks(&quiet, c.repo, c.t, c.inWiki, true)
}
