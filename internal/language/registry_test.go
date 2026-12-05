package language

import "testing"

type fake struct{ id, ext string }

func (f fake) ID() string                       { return f.id }
func (f fake) Extensions() []string             { return []string{f.ext} }
func (f fake) ValidateTarget(string) error      { return nil }
func (f fake) Generate(Request) (Result, error) { return Result{}, nil }
func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fake{"go", ".go"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Select("x.go", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Select("x.go", "go"); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct{ path, id string }{{"x.py", ""}, {"x.py", "go"}, {"x.go", "python"}} {
		if _, err := r.Select(v.path, v.id); err == nil {
			t.Fatalf("expected error: %+v", v)
		}
	}
	if r.Register(fake{"go", ".x"}) == nil || r.Register(fake{"other", ".go"}) == nil {
		t.Fatal("expected registration conflict")
	}
}
