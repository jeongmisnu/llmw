package viewer

import (
	"strings"
	"testing"
)

type fakeLinker struct{}

func (fakeLinker) WikiLink(t string) (string, string, bool) {
	if t == "ADR-0001" || t == "myapp:ADR-0002" {
		return "/d/x/" + t, "제목", true
	}
	return "", "", false
}
func (fakeLinker) RelLink(t string) string { return "/rel/" + t }
func (fakeLinker) Image(t string) (string, bool, bool) {
	if strings.HasPrefix(t, "https://") {
		return "", true, false
	}
	if strings.Contains(t, "missing") {
		return "", false, false
	}
	return "/a/" + t, false, true
}

func TestRender(t *testing.T) {
	src := "## 제목 하나\n" +
		"문단 **굵게** *기울임* `코드 <b>` [[ADR-0001]] [[myapp:ADR-0002]] [[ADR-9999]]\n" +
		"snake_case_name 그대로\n\n" +
		"- 하나\n  - 안쪽\n- 둘 [링크](../a.md)\n\n" +
		"1. 첫째\n2. 둘째\n\n" +
		"| 가 | 나 |\n| --- | ---: |\n| `a\\|b` | 2 |\n\n" +
		"```go\nx := \"<script>\"\n```\n\n" +
		"> 인용\n\n---\n\n" +
		"<script>alert(1)</script>\n" +
		"[나쁜](javascript:alert(1)) https://example.com/a.\n"
	got, toc := Render(src, fakeLinker{})
	for _, want := range []string{
		`<h2 id="제목-하나">제목 하나</h2>`,
		"<strong>굵게</strong>", "<em>기울임</em>", "<code>코드 &lt;b&gt;</code>",
		`<a class="wl" href="/d/x/ADR-0001"`, `href="/d/x/myapp:ADR-0002"`,
		`<span class="wl broken" title="없는 문서">ADR-9999</span>`,
		"snake_case_name",
		"<ul>\n<li>하나\n<ul>\n<li>안쪽\n</li>\n</ul>\n</li>",
		`<a href="/rel/../a.md">링크</a>`,
		"<ol>\n<li>첫째", `<th class="a-right">나</th>`, "<code>a|b</code>",
		`<pre><code class="lang-go">x := &#34;&lt;script&gt;&#34;</code></pre>`,
		"<blockquote>\n<p>인용</p>", "<hr>",
		"&lt;script&gt;alert(1)&lt;/script&gt;",
		`<a href="https://example.com/a" target="_blank" rel="noopener noreferrer">https://example.com/a</a>.`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("없음: %q\n---\n%s", want, got)
		}
	}
	if strings.Contains(got, `href="javascript`) || strings.Contains(got, "<script>") {
		t.Errorf("위험한 출력:\n%s", got)
	}
	if len(toc) != 1 || toc[0].ID != "제목-하나" {
		t.Errorf("목차: %+v", toc)
	}
}

// 제목 끝 숨김 항목 ID {#i3}는 보이지 않고 앵커가 된다 (ADR-0031).
func TestRenderHidesItemID(t *testing.T) {
	got, toc := Render("### 비밀번호 {#i3}\n본문\n", fakeLinker{})
	if !strings.Contains(got, `<h3 id="i3">비밀번호</h3>`) || strings.Contains(got, "{#") {
		t.Fatalf("render: %q", got)
	}
	if len(toc) != 1 || toc[0].Text != "비밀번호" || toc[0].ID != "i3" {
		t.Fatalf("toc: %+v", toc)
	}
}
