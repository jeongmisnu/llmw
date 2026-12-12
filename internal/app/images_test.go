package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 이미지 (SPEC-doc-images): attach → show → save → diff → restore, 크기 한도, check.
func TestImages(t *testing.T) {
	w := newWiki(t)
	W := func(args ...string) (int, string, string) {
		return run(append([]string{"--wiki", w, "-p", "aa"}, args...)...)
	}
	if code, out, errw := runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "화면 결정", "--summary", "요약", "--body", "-"); code != ExitOK {
		t.Fatalf("new: %d %s %s", code, out, errw)
	}
	// \r\n이 든 내용: 줄바꿈을 손대면 깨진다
	png := []byte("\x89PNG\r\n\x1a\n first version \r\n")
	src := filepath.Join(t.TempDir(), "My Shot!.PNG")
	os.WriteFile(src, png, 0o644)

	if code, _, _ := W("attach", "ADR-0001", filepath.Join(t.TempDir(), "x.svg")); code == ExitOK {
		t.Fatal("svg를 받음")
	}
	if code, out, errw := W("attach", "ADR-0001", src, "--alt", "로그인 [오류] 화면"); code != ExitOK || !strings.Contains(out, "ADR-0001-My-Shot.png") {
		t.Fatalf("attach: %d %s %s", code, out, errw)
	}
	img := filepath.Join(w, "projects", "aa", "assets", "ADR-0001-My-Shot.png")
	if b, err := os.ReadFile(img); err != nil || !bytes.Equal(b, png) {
		t.Fatalf("복사한 이미지: %v %q", err, b)
	}
	docs, _ := filepath.Glob(filepath.Join(w, "projects", "aa", "decisions", "ADR-0001*.md"))
	doc, _ := os.ReadFile(docs[0])
	if !strings.Contains(string(doc), "![로그인 (오류) 화면](../assets/ADR-0001-My-Shot.png)") {
		t.Fatalf("문서에 줄이 없음:\n%s", doc)
	}
	if code, out, _ := W("show", "ADR-0001"); code != ExitOK || !strings.Contains(out, "projects/aa/assets/ADR-0001-My-Shot.png") || strings.Contains(out, "first version") {
		t.Fatalf("show: %d %s", code, out)
	}
	if code, out, _ := W("show", "--images", "ADR-0001"); code != ExitOK || strings.TrimSpace(out) != img {
		t.Fatalf("show --images: %d %q", code, out)
	}
	if code, out, errw := W("check"); strings.Contains(out+errw, "이미지") {
		t.Fatalf("check 이미지 경고: %d %s %s", code, out, errw)
	}
	if code, out, errw := W("save", "-m", "처음"); code != ExitOK || !strings.Contains(out, "처음") {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}
	// 바꾸면 diff는 크기 한 줄
	os.WriteFile(img, append(png, "second"...), 0o644)
	if code, out, _ := W("diff", "ADR-0001"); code != ExitOK || !strings.Contains(out, "M projects/aa/assets/ADR-0001-My-Shot.png") || !strings.Contains(out, "→") || strings.Contains(out, "second") {
		t.Fatalf("diff: %d %s", code, out)
	}
	// 저장된 이미지를 바꾸거나 지우면 사용자 허락이 있어야 저장된다
	if code, _, errw := W("save", "-m", "둘째"); code != ExitNeedsApproval || !strings.Contains(errw, "M projects/aa/assets/ADR-0001-My-Shot.png") {
		t.Fatalf("허락 없이 이미지 변경을 저장함: %d %s", code, errw)
	}
	if code, out, errw := W("save", "-m", "둘째", "--approved", "그림 바꿔"); code != ExitOK {
		t.Fatalf("허락한 save: %d %s %s", code, out, errw)
	}
	if b, _ := os.ReadFile(filepath.Join(w, ".llmw", "saves", "000002.md")); !strings.Contains(string(b), "- approved: 그림 바꿔") {
		t.Fatalf("허락이 저장 기록에 없음:\n%s", b)
	}
	// 지우면 check·save가 멈춘다
	os.Remove(img)
	if code, out, _ := W("check"); code != ExitFail || !strings.Contains(out, "이미지 파일 없음") {
		t.Fatalf("check 없는 이미지: %d %s", code, out)
	}
	if code, _, errw := W("save"); code != ExitFail || !strings.Contains(errw, "이미지 파일 없음") {
		t.Fatalf("save가 안 멈춤: %d %s", code, errw)
	}
	// 문서를 되돌리면 그때의 이미지도 그대로 돌아온다
	if code, out, errw := W("restore", "ADR-0001", "--save", "1"); code != ExitOK || !strings.Contains(out, "ADR-0001-My-Shot.png") {
		t.Fatalf("restore: %d %s %s", code, out, errw)
	}
	if b, _ := os.ReadFile(img); !bytes.Equal(b, png) {
		t.Fatalf("되돌린 이미지가 다름: %q", b)
	}
	// 경로로 되돌리기도 바이트 그대로
	if code, _, errw := W("restore", "projects/aa/assets/ADR-0001-My-Shot.png", "--save", "2"); code != ExitOK {
		t.Fatalf("restore 경로: %s", errw)
	}
	if b, _ := os.ReadFile(img); !bytes.Equal(b, append(png, "second"...)) {
		t.Fatalf("경로로 되돌린 이미지가 다름: %q", b)
	}
	// 크기 한도: 넘으면 save가 아무것도 쓰지 않고 멈춘다
	os.WriteFile(filepath.Join(w, ".llmw", "config"), []byte("lang: ko\nimage_max_mb: 1\n"), 0o644)
	os.MkdirAll(filepath.Join(w, "assets"), 0o755)
	os.WriteFile(filepath.Join(w, "assets", "big.png"), bytes.Repeat([]byte("x"), 2<<20), 0o644)
	if code, _, errw := W("save"); code != ExitFail || !strings.Contains(errw, "크기 한도") || !strings.Contains(errw, "assets/big.png") {
		t.Fatalf("크기 한도: %d %s", code, errw)
	}
	if code, out, _ := W("check", "--strict"); !strings.Contains(out, "assets/big.png") {
		t.Fatalf("안 쓰는 이미지: %d %s", code, out)
	}
}

// 번호가 겹쳐 새 번호를 받는 문서의 `<옛ID>-*` 이미지는 이름과 참조가 함께 바뀐다.
func TestRenumberImages(t *testing.T) {
	w := newWiki(t)
	if code, out, errw := runIn(t, adrBody, "--wiki", w, "-p", "aa", "new", "adr", "첫 결정", "--summary", "요약", "--body", "-"); code != ExitOK {
		t.Fatalf("new: %d %s %s", code, out, errw)
	}
	dir := filepath.Join(w, "projects", "aa", "decisions")
	docs, _ := filepath.Glob(filepath.Join(dir, "ADR-0001*.md"))
	b, _ := os.ReadFile(docs[0])
	other := strings.Replace(string(b), "첫 결정", "다른 결정", 1) + "\n![도식](../assets/ADR-0001-flow.png)\n"
	dup := filepath.Join(dir, "ADR-0001-other.md")
	os.WriteFile(dup, []byte(other), 0o644)
	os.MkdirAll(filepath.Join(w, "projects", "aa", "assets"), 0o755)
	os.WriteFile(filepath.Join(w, "projects", "aa", "assets", "ADR-0001-flow.png"), []byte("png"), 0o644)
	code, out, errw := run("--wiki", w, "-p", "aa", "renumber", "ADR-0001", "--path", "projects/aa/decisions/ADR-0001-other.md")
	if code != ExitOK || !strings.Contains(out, "ADR-0002-flow.png") {
		t.Fatalf("renumber: %d %s %s", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "assets", "ADR-0002-flow.png")); err != nil {
		t.Fatal("이미지 이름이 안 바뀜")
	}
	nb, _ := os.ReadFile(filepath.Join(dir, "ADR-0002-other.md"))
	if !strings.Contains(string(nb), "](../assets/ADR-0002-flow.png)") {
		t.Fatalf("참조가 안 바뀜:\n%s", nb)
	}
}
