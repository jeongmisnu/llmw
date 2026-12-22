package dict

import "testing"

func TestWords(t *testing.T) {
	for in, want := range map[string]string{"회의실은": "회의실", "머지해줘": "머지", "방은": "방은", "사과": "사과"} {
		if got := StripEnding(in); got != want {
			t.Errorf("StripEnding(%q) = %q, want %q", in, got, want)
		}
	}
	if !IsStop("머지") || !IsStop("어떻게") || IsStop("회의실") {
		t.Error("IsStop")
	}
	if WordStartIn("나머지 일", "머지") || !WordStartIn("어제 머지했다", "머지") || !WordStartIn("머지", "머지") {
		t.Error("WordStartIn")
	}
	docs := []string{"사과 빨강", "사과 초록", "사과 노랑", "포도 보라"}
	ps := Check(docs, "과일", 7, []string{"방", "머지해", "사과", "포도", ""})
	kinds := map[string]string{}
	for _, p := range ps {
		kinds[p.Word] = p.Kind
	}
	if kinds["방"] != ProblemShort || kinds["머지해"] != ProblemStop || kinds["사과"] != ProblemCommon || kinds["과일"] != ProblemMany || kinds["포도"] != "" {
		t.Fatalf("Check: %+v", ps)
	}
	for _, p := range ps {
		if p.Kind == ProblemCommon && (p.N != 3 || p.Total != 4) {
			t.Fatalf("Common N/Total: %+v", p)
		}
	}
}
