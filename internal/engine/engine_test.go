package engine

import (
	"testing"

	"github.com/jeongmisnu/llmw/internal/wiki"
)

type fake struct{ name string }

func (f fake) Name() string                                            { return f.name }
func (fake) Meta(*wiki.Wiki, Query) []*wiki.Doc                        { return nil }
func (fake) Lines(*wiki.Wiki, Query) (map[string][]string, []DocLines) { return nil, nil }
func (fake) Docs(*wiki.Wiki, Query) []DocHit                           { return nil }
func (fake) Related(*wiki.Wiki, Query) []RelatedHit                    { return nil }

func TestRegistry(t *testing.T) {
	if Default() != nil {
		t.Fatal("builtin을 가져오지 않았는데 기본 엔진이 있음")
	}
	Register(fake{"zz"})
	Register(fake{DefaultName})
	if s, ok := Get("zz"); !ok || s.Name() != "zz" {
		t.Fatal("Get")
	}
	if Default() == nil || Default().Name() != DefaultName {
		t.Fatal("Default")
	}
	if n := Names(); len(n) != 2 || n[0] != DefaultName {
		t.Fatalf("Names: %v", n)
	}
}
