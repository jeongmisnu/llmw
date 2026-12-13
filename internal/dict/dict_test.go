package dict

import (
	"errors"
	"os"
	"reflect"
	"testing"
)

func TestSynonymsAndPhrases(t *testing.T) {
	common := &File{Words: []Word{{Term: "step", Same: []string{"tick"}}}}
	proj := &File{
		Words: []Word{{Term: "Mixed", Same: []string{"half", "mixed child"}, Items: []string{"q.mix", "power.*"}}, {Term: "tick", Same: []string{"frame"}}},
		Items: []Item{{ID: "i3", Doc: "SPEC-x", Title: "Weather", Same: []string{"climate"}}},
	}
	s := Synonyms(common, proj)
	if !reflect.DeepEqual(s["half"], []string{"mixed", "mixed child", "q.mix", "power.*"}) {
		t.Errorf("half: %v", s["half"])
	}
	if !reflect.DeepEqual(s["tick"], []string{"frame"}) { // 프로젝트가 이긴다
		t.Errorf("tick: %v", s["tick"])
	}
	if !reflect.DeepEqual(s["step"], []string{"tick"}) {
		t.Errorf("step: %v", s["step"])
	}
	if !reflect.DeepEqual(s["climate"], []string{"weather"}) {
		t.Errorf("item same: %v", s["climate"])
	}
	if got := MergePhrases([]string{"a", "mixed", "child", "b"}, s); !reflect.DeepEqual(got, []string{"a", "mixed child", "b"}) {
		t.Errorf("phrases: %v", got)
	}
}

func TestSaveLoadEdited(t *testing.T) {
	dir := t.TempDir()
	f, err := Load(dir)
	if err != nil || len(f.Words) != 0 {
		t.Fatalf("empty: %v %v", f, err)
	}
	if ok, _ := f.Add("step", []string{"tick", "tick", " "}, nil); !ok {
		t.Fatal("add")
	}
	if ok, _ := f.Add("STEP", []string{"tick"}, nil); ok {
		t.Fatal("add again changed")
	}
	f.Items = append(f.Items, Item{ID: "i2", Doc: "SPEC-x", Title: "t"})
	if ok, err := f.Add("SPEC-x#i2", []string{"alias"}, nil); !ok || err != nil {
		t.Fatalf("item add: %v", err)
	}
	if _, err := f.Add("SPEC-x#i9", []string{"a"}, nil); err == nil {
		t.Fatal("missing item")
	}
	if err := f.Save(dir); err != nil {
		t.Fatal(err)
	}
	g, err := Load(dir)
	if err != nil || !reflect.DeepEqual(g.Words[0].Same, []string{"tick"}) || g.Items[0].Same[0] != "alias" {
		t.Fatalf("load: %+v %v", g, err)
	}
	b, _ := os.ReadFile(Path(dir))
	b[len(b)-10] = 'x'
	os.WriteFile(Path(dir), b, 0o644)
	if _, err := Load(dir); !errors.Is(err, ErrEdited) && err == nil {
		t.Fatalf("edited: %v", err)
	}
}
