package locate

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// llmw 저장소(공개)에는 예시 위키와 테스트용 위키만 있어야 한다.
// 사용자의 실제 기획이 실수로 섞여 들어오면 이 테스트가 실패한다.
func TestNoPersonalWikiInRepo(t *testing.T) {
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	if b, err := os.ReadFile(filepath.Join(repo, "go.mod")); err != nil || !strings.HasPrefix(string(b), "module github.com/jeongmisnu/llmw") {
		t.Skip("llmw 저장소 루트를 못 찾음")
	}
	allowed := func(rel string) bool {
		first := strings.Split(rel, "/")[0]
		return first == "example" || first == "example-ko" || strings.Contains("/"+rel+"/", "/testdata/")
	}
	filepath.WalkDir(repo, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(repo, p)
		rel = filepath.ToSlash(rel)
		switch d.Name() {
		case ".git", "dist", "node_modules":
			return filepath.SkipDir
		case "saves", "objects":
			// testdata/compat: 공개 llmw로 만든 시험용 위키의 저장 기록 (업그레이드 회귀 시험, 내용은 지어낸 예시)
			if filepath.Base(filepath.Dir(p)) == MarkerDir && !strings.Contains("/"+rel+"/", "/testdata/compat/") {
				t.Errorf("llmw 저장 기록이 저장소 안에 있음: %s (개인 기록일 수 있음, 지우세요)", rel)
			}
		}
		if rel != "." && IsWiki(p) && !allowed(rel) {
			t.Errorf("예시가 아닌 위키가 저장소 안에 있음: %s (개인 기획을 공개 저장소에 올리지 마세요)", rel)
			return filepath.SkipDir
		}
		if rel != "." && !allowed(rel) {
			for _, name := range []string{"decisions", "specs", "plans", "questions", "sessions"} {
				if d.Name() == name {
					if md, _ := filepath.Glob(filepath.Join(p, "*-*.md")); len(md) > 0 {
						t.Errorf("위키 문서처럼 보이는 파일이 예시 밖에 있음: %s", rel)
					}
				}
			}
		}
		return nil
	})
}
