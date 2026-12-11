package wiki

import (
	"reflect"
	"testing"
)

func TestParseFrontMatter(t *testing.T) {
	text := "---\nid: ADR-0001\nstatus: confirmed   # proposed | confirmed\nrelated: [ADR-0002, myapp:Q-0001]\nempty: []\nnone:\n---\n\n## 결정\n본문"
	meta, body := ParseFrontMatter(text)
	if meta.Get("id") != "ADR-0001" || meta.Get("status") != "confirmed" {
		t.Fatalf("값: %#v", meta)
	}
	if got := meta["related"].Items(); !reflect.DeepEqual(got, []string{"ADR-0002", "myapp:Q-0001"}) {
		t.Fatalf("목록: %#v", got)
	}
	if !meta["empty"].Empty() || !meta["none"].Empty() || !meta.Has("none") {
		t.Fatalf("빈 값: %#v", meta)
	}
	if body != "\n\n## 결정\n본문" {
		t.Fatalf("본문: %q", body)
	}
}

func TestParseFrontMatterNone(t *testing.T) {
	for _, text := range []string{"", "본문만", "---\n닫는 줄 없음"} {
		meta, body := ParseFrontMatter(text)
		if len(meta) != 0 || body != text {
			t.Fatalf("%q → %#v %q", text, meta, body)
		}
	}
}
