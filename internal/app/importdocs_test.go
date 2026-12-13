package app

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestImportFolder(t *testing.T) {
	w := newWiki(t)
	repo := t.TempDir()
	png := "\x89PNG\r\n\x1a\n pic \r\n"
	writeTree(t, repo, map[string]string{
		"README.md": "# My App\n\nA tool that does things.\n\nSee [setup](docs/setup.md#run) and [site](https://example.com).\n",
		"docs/setup.md": "# Setup guide\n\n## Install\n- step one\n- step two\n\n![](img/shot.png)\n![remote](https://example.com/a.png)\n\n" +
			"```\n[not a link](README.md)\n```\n\nBack to [home](../README.md).\n",
		"docs/img/shot.png":        png,
		"docs/notes.txt":           "not markdown",
		"node_modules/x/README.md": "# skip me\n",
		".github/ISSUE.md":         "# skip me too\n",
		"docs/_index/gen.md":       "# generated\n",
	})
	before := readF(t, repo, "docs", "setup.md")

	code, out, errw := run("--wiki", w, "-p", "aa", "import", repo)
	if code != ExitOK {
		t.Fatalf("preview: %d %s %s", code, out, errw)
	}
	for _, want := range []string{"SPEC-readme", "SPEC-setup", "README.md", "docs/setup.md", "llmw import --apply"} {
		if !strings.Contains(out, want) {
			t.Errorf("preview misses %q: %s", want, out)
		}
	}
	if strings.Contains(out, "skip me") || strings.Contains(out, "node_modules") {
		t.Errorf("preview shows skipped folders: %s", out)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "specs", "readme.md")); err == nil {
		t.Fatal("preview wrote a document")
	}
	plan := filepath.Join(w, ".llmw", "import-plan.tsv")
	// 사용자가 README를 PLAN으로 바꾼다
	p := readF(t, plan)
	p = strings.Replace(p, "spec\treadme\t", "plan\tapp\t", 1)
	os.WriteFile(plan, []byte(p), 0o644)

	code, out, errw = run("--wiki", w, "-p", "aa", "import", "--apply")
	if code != ExitOK {
		t.Fatalf("apply: %d %s %s", code, out, errw)
	}
	if !strings.Contains(out, "0 missing") && !strings.Contains(out, "빠진 줄 0") {
		t.Errorf("no zero-missing line: %s", out)
	}
	setup := readF(t, w, "projects", "aa", "specs", "setup.md")
	for _, want := range []string{
		"id: SPEC-setup", "title: Setup guide", "imported_from: " + filepath.Base(repo) + "/docs/setup.md",
		"## TL;DR", "## Install\n- step one\n- step two",
		"![shot](../assets/SPEC-setup-shot.png)", "![remote](https://example.com/a.png)",
		"[not a link](README.md)", "Back to home ([[PLAN-app]]).",
	} {
		if !strings.Contains(setup, want) {
			t.Errorf("setup.md misses %q:\n%s", want, setup)
		}
	}
	if strings.Contains(setup, "# Setup guide") {
		t.Errorf("H1 kept in body:\n%s", setup)
	}
	app := readF(t, w, "projects", "aa", "plans", "app.md")
	if !strings.Contains(app, "See setup ([[SPEC-setup]]) and [site](https://example.com).") || !strings.Contains(app, "summary: A tool that does things.") {
		t.Errorf("app.md:\n%s", app)
	}
	if got := readF(t, w, "projects", "aa", "assets", "SPEC-setup-shot.png"); got != png {
		t.Errorf("image not copied")
	}
	if readF(t, repo, "docs", "setup.md") != before {
		t.Fatal("original changed")
	}
	if _, err := os.Stat(plan); err == nil {
		t.Error("plan left behind after apply")
	}
	// 대응표 LOG
	logs, _ := filepath.Glob(filepath.Join(w, "projects", "aa", "sessions", "LOG-*.md"))
	if len(logs) != 1 {
		t.Fatalf("logs: %v", logs)
	}
	lg := readF(t, logs[0])
	if !strings.Contains(lg, "| `docs/setup.md` | [[SPEC-setup]] |") || !strings.Contains(lg, "| 0 |") {
		t.Errorf("log:\n%s", lg)
	}
	checkClean(t, w, "after import")
	if code, out, errw := run("--wiki", w, "save", "-m", "import"); code != ExitOK {
		t.Fatalf("save: %d %s %s", code, out, errw)
	}

	// 다시 돌려도 이미 가져온 것은 빠진다
	code, out, _ = run("--wiki", w, "-p", "aa", "import", repo)
	if code != ExitOK || !strings.Contains(out, "SPEC-setup") || strings.Contains(out, "+ SPEC-setup") {
		t.Errorf("second preview: %d %s", code, out)
	}
}

func TestImportChangedSource(t *testing.T) {
	w := newWiki(t)
	repo := t.TempDir()
	writeTree(t, repo, map[string]string{"a.md": "# A\n\ntext\n"})
	if code, out, errw := run("--wiki", w, "-p", "aa", "import", repo); code != ExitOK {
		t.Fatalf("preview: %d %s %s", code, out, errw)
	}
	writeTree(t, repo, map[string]string{"a.md": "# A\n\nchanged\n"})
	code, out, errw := run("--wiki", w, "-p", "aa", "import", "--apply")
	if code == ExitOK || !strings.Contains(errw, "a.md") {
		t.Fatalf("apply after change: %d %s %s", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(w, "projects", "aa", "specs", "a.md")); err == nil {
		t.Fatal("wrote a document from a changed source")
	}
	if code, _, _ := run("--wiki", w, "-p", "aa", "import", "--apply", "extra"); code != ExitUsage {
		t.Errorf("usage not checked")
	}
	if code, _, _ := run("--wiki", w, "-p", "aa", "import", w); code == ExitOK {
		t.Errorf("importing the wiki itself was allowed")
	}
}

func TestImportNotionZip(t *testing.T) {
	w := newWiki(t)
	var inner bytes.Buffer
	zw := zip.NewWriter(&inner)
	add := func(zw *zip.Writer, name, body string) {
		f, _ := zw.Create(name)
		f.Write([]byte(body))
	}
	id1 := "0123456789abcdef0123456789abcdef"
	id2 := "fedcba9876543210fedcba9876543210"
	add(zw, "Roadmap "+id1+".md", "# Roadmap\n\nPlans for next year.\n\n[Meeting notes](Roadmap%20"+id1+"/Meeting%20notes%20"+id2+".md)\n\n![](Roadmap%20"+id1+"/Untitled.png)\n")
	add(zw, "Roadmap "+id1+"/Meeting notes "+id2+".md", "# Meeting notes\n\n- 회의 내용\n")
	add(zw, "Roadmap "+id1+"/Untitled.png", "\x89PNG\r\n\x1a\n")
	add(zw, "Roadmap "+id1+"/Tasks "+id2+".csv", "a,b\n")
	zw.Close()
	var outer bytes.Buffer
	zo := zip.NewWriter(&outer)
	f, _ := zo.Create("Export-Part-1.zip")
	f.Write(inner.Bytes())
	zo.Close()
	zfile := filepath.Join(t.TempDir(), "Export.zip")
	os.WriteFile(zfile, outer.Bytes(), 0o644)

	code, out, errw := run("--wiki", w, "import", zfile)
	if code != ExitOK || !strings.Contains(out, "SPEC-roadmap ") || !strings.Contains(out, "SPEC-roadmap-meeting-notes") || !strings.Contains(out, ".csv") {
		t.Fatalf("preview: %d %s %s", code, out, errw)
	}
	if code, out, errw = run("--wiki", w, "import", "--apply"); code != ExitOK {
		t.Fatalf("apply: %d %s %s", code, out, errw)
	}
	road := readF(t, w, "specs", "roadmap.md")
	for _, want := range []string{"title: Roadmap", "Meeting notes ([[SPEC-roadmap-meeting-notes]])", "](../assets/SPEC-roadmap-Untitled.png)"} {
		if !strings.Contains(road, want) {
			t.Errorf("roadmap misses %q:\n%s", want, road)
		}
	}
	if m := readF(t, w, "specs", "roadmap-meeting-notes.md"); !strings.Contains(m, "- 회의 내용") || !strings.Contains(m, "title: Meeting notes") {
		t.Errorf("meeting notes:\n%s", m)
	}
	checkClean(t, w, "after notion import")
}

func TestImportFrontMatter(t *testing.T) {
	w := newWiki(t)
	repo := t.TempDir()
	writeTree(t, repo, map[string]string{
		"guide.md": "---\nid: sys.weather\ntitle: \"Weather\"\nsummary: \"Daily weather: fronts, rain # and snow\"\n---\n\n# Weather: daily\n\n## Why\n- because\n",
		"bare.md":  "---\ntitle: Only front matter\n---\nbody line\n",
	})
	if code, out, errw := run("--wiki", w, "import", repo); code != ExitOK || !strings.Contains(out, "SPEC-guide") {
		t.Fatalf("preview: %d %s %s", code, out, errw)
	}
	code, out, errw := run("--wiki", w, "import", "--apply")
	if code != ExitOK || !strings.Contains(out, "0 missing") && !strings.Contains(out, "빠진 줄 0") {
		t.Fatalf("apply: %d %s %s", code, out, errw)
	}
	g := readF(t, w, "specs", "guide.md")
	for _, want := range []string{"title: Weather: daily", "summary: Daily weather: fronts, rain ＃ and snow",
		"```yaml\n---\nid: sys.weather\ntitle: \"Weather\"", "---\n```\n\n## Why\n- because"} {
		if !strings.Contains(g, want) {
			t.Errorf("guide misses %q:\n%s", want, g)
		}
	}
	if b := readF(t, w, "specs", "bare.md"); !strings.Contains(b, "title: Only front matter") || !strings.Contains(b, "summary: body line") {
		t.Errorf("bare:\n%s", b)
	}
	checkClean(t, w, "front matter import")
}
