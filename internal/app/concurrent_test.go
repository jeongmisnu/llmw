package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jeongmisnu/llmw/internal/store"
	"github.com/jeongmisnu/llmw/internal/wiki"
)

// 여러 AI가 동시에 llmw로 쓰는 경우 (SPEC-llmw-concurrency). 실제 프로세스 여럿을 동시에 돌려
// 성공이라 알린 변경은 모두 남고, 변경 이력 수가 성공 수와 같고, 읽는 쪽이 반쪽 파일을 보지 않는지 본다.

// llmwProc은 이 테스트 바이너리를 llmw 프로세스 하나로 돌린다 (TestMain의 LLMW_TEST_RUN).
func llmwProc(args ...string) (int, string) {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "LLMW_TEST_RUN=1", "LLMW_LANG=en")
	out, _ := cmd.CombinedOutput()
	return cmd.ProcessState.ExitCode(), string(out)
}

// parallel은 f(i)를 n개 동시에 돌리고 성공(종료 코드 0) 수를 센다.
func parallel(n int, f func(i int) []string) (ok int, outs []string) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			code, out := llmwProc(f(i)...)
			mu.Lock()
			defer mu.Unlock()
			if code == ExitOK {
				ok++
			}
			outs = append(outs, out)
		}(i)
	}
	wg.Wait()
	return ok, outs
}

func TestConcurrentNew(t *testing.T) {
	w := newWiki(t)
	const n = 16
	ok, outs := parallel(n, func(i int) []string {
		return []string{"--wiki", w, "new", "adr", fmt.Sprintf("decision %d", i), "--summary", "s"}
	})
	if ok != n {
		t.Fatalf("성공 %d/%d\n%s", ok, n, strings.Join(outs, "\n"))
	}
	files, _ := filepath.Glob(filepath.Join(w, "decisions", "ADR-*.md"))
	titles := map[string]bool{}
	for _, f := range files {
		b, _ := os.ReadFile(f)
		m, _ := wiki.ParseFrontMatter(string(b))
		titles[m.Get("title")] = true
	}
	if len(files) != n || len(titles) != n {
		t.Fatalf("문서 %d개, 제목 %d개 (기대 %d): 번호가 겹쳐 덮어쓴 문서가 있다", len(files), len(titles), n)
	}
}

func TestConcurrentEditsKeepEveryChange(t *testing.T) {
	w := newWiki(t)
	body := "## 배경\n줄A 원래\n\n## 결정\n줄B 원래\n"
	if code, out, errw := run("--wiki", w, "new", "adr", "기준", "--summary", "s", "--body", body); code != ExitOK {
		t.Fatal(out, errw)
	}
	const n = 10
	ok, outs := parallel(n, func(i int) []string {
		return []string{"--wiki", w, "set", "ADR-0001", fmt.Sprintf("related+=Q-%04d", 100+i)}
	})
	got := regexp.MustCompile(`Q-01\d\d`).FindAllString(readF(t, w, "decisions", "ADR-0001.md"), -1)
	if ok != n || len(got) != n {
		t.Fatalf("성공 %d, 남은 related %d (기대 %d)\n%s", ok, len(got), n, strings.Join(outs, "\n"))
	}

	// 끝맺은 문서: 같은 문서의 다른 줄을 동시에 고쳐도 두 고침과 변경 이력이 모두 남는다.
	if code, out, errw := run("--wiki", w, "set", "ADR-0001", "confirmed", "--approved", "확정"); code != ExitOK {
		t.Fatal(out, errw)
	}
	before := strings.Count(readF(t, w, "history", "ADR-0001.md"), "\n## ")
	ok, outs = parallel(2, func(i int) []string {
		line := []string{"줄A", "줄B"}[i]
		return []string{"--wiki", w, "fix", "ADR-0001", line + " 원래", line + " 바꿈", "--note", "n", "--approved", "고쳐"}
	})
	text := readF(t, w, "decisions", "ADR-0001.md")
	after := strings.Count(readF(t, w, "history", "ADR-0001.md"), "\n## ")
	if ok != 2 || !strings.Contains(text, "줄A 바꿈") || !strings.Contains(text, "줄B 바꿈") || after-before != 2 {
		t.Fatalf("성공 %d, 이력 +%d\n%s\n%s", ok, after-before, text, strings.Join(outs, "\n"))
	}
	if code, out := llmwProc("--wiki", w, "check"); strings.Contains(out, "history") && code != ExitOK {
		t.Fatalf("이력 경고: %s", out)
	}
}

func TestConcurrentSavesRecordOnce(t *testing.T) {
	w := newWiki(t)
	if code, out, errw := run("--wiki", w, "save", "-m", "처음"); code != ExitOK {
		t.Fatal(out, errw)
	}
	const n = 5
	parallel(n, func(i int) []string {
		return []string{"--wiki", w, "new", "adr", fmt.Sprintf("d%d", i), "--summary", "s"}
	})
	parallel(n, func(i int) []string { return []string{"--wiki", w, "save", "-m", fmt.Sprintf("AI %d", i)} })
	saves, _ := filepath.Glob(filepath.Join(w, store.Dir, store.SavesDir, "*.md"))
	seen := map[string]int{}
	for _, f := range saves {
		for _, m := range regexp.MustCompile(`decisions/ADR-\d+\.md`).FindAllString(readF(t, f), -1) {
			seen[m]++
		}
	}
	if len(seen) != n {
		t.Fatalf("저장 기록에 든 문서 %d개 (기대 %d): %v", len(seen), n, seen)
	}
	for f, c := range seen {
		if c != 1 {
			t.Fatalf("%s가 저장 기록에 %d번 (같은 변경을 두 저장이 기록)", f, c)
		}
	}
}

// 쓰는 동안 읽는 쪽(show, 뷰어)은 문서를 늘 온전히 본다.
func TestReadWhileWriting(t *testing.T) {
	w := newWiki(t)
	if code, out, errw := run("--wiki", w, "new", "adr", "기준", "--summary", "s", "--body", "## 배경\n줄A\n"); code != ExitOK {
		t.Fatal(out, errw)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 20; i++ {
			llmwProc("--wiki", w, "fix", "ADR-0001", "줄A", "줄A ", "--note", "n")
			llmwProc("--wiki", w, "fix", "ADR-0001", "줄A ", "줄A", "--note", "n")
		}
	}()
	reads := 0
	for {
		select {
		case <-done:
			if reads == 0 {
				t.Skip("읽기를 한 번도 못 함")
			}
			return
		default:
		}
		reads++
		if code, out := llmwProc("--wiki", w, "show", "ADR-0001"); code != ExitOK {
			t.Fatalf("읽기 %d번째에 실패: %s", reads, out)
		}
	}
}

func TestBusyWikiWritesNothing(t *testing.T) {
	w := newWiki(t)
	l, err := store.LockWiki(w, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Unlock()
	old, oldN := store.LockWait, store.LockNotice
	store.LockWait, store.LockNotice = 300e6, 100e6
	defer func() { store.LockWait, store.LockNotice = old, oldN }()
	code, out, errw := run("--wiki", w, "new", "adr", "막힘", "--summary", "s")
	if code != ExitBusy || !strings.Contains(errw, "llmw") {
		t.Fatalf("%d %s %s", code, out, errw)
	}
	if files, _ := filepath.Glob(filepath.Join(w, "decisions", "ADR-*.md")); len(files) != 0 {
		t.Fatalf("잠긴 위키에 썼다: %v", files)
	}
	l.Unlock()
	if code, out, errw := run("--wiki", w, "new", "adr", "풀림", "--summary", "s"); code != ExitOK {
		t.Fatalf("풀린 뒤: %d %s %s", code, out, errw)
	}
}
