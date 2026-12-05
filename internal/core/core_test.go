package core_test

import (
	"github.com/agentiswho/testgen/internal/core"
	"github.com/agentiswho/testgen/internal/language"
	"github.com/agentiswho/testgen/internal/language/golang"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func engine() core.Engine {
	r := language.NewRegistry()
	_ = r.Register(golang.Adapter{})
	return core.Engine{Registry: r}
}
func TestGenerate(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "nested", "user_test.go")
	e := engine()
	r, err := e.Generate(core.Request{Path: p, Name: "Reject invalid password", Comment: "first\nsecond", Package: "user", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Dir(p)); !os.IsNotExist(err) {
		t.Fatal("dry run created directory")
	}
	if !strings.Contains(string(r.Source), "// first\n// second") || !strings.Contains(string(r.Source), "t.Fatal(\"test not implemented\")") {
		t.Fatal(string(r.Source))
	}
	_, err = e.Generate(core.Request{Path: p, Name: "Reject invalid password", Package: "user"})
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(p)
	_, err = e.Generate(core.Request{Path: p, Name: "Reject invalid password"})
	if err == nil {
		t.Fatal("expected duplicate")
	}
	after, _ := os.ReadFile(p)
	if string(before) != string(after) {
		t.Fatal("changed on error")
	}
	_, err = e.Generate(core.Request{Path: p, Name: "Another"})
	if err != nil {
		t.Fatal(err)
	}
	after, _ = os.ReadFile(p)
	if !strings.Contains(string(after), "TestAnother") || !strings.Contains(string(after), "TestRejectInvalidPassword") {
		t.Fatal(string(after))
	}
}
func TestInvalidSource(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x_test.go")
	_ = os.WriteFile(p, []byte("not Go"), 0600)
	_, err := engine().Generate(core.Request{Path: p, Name: "hello"})
	if err == nil {
		t.Fatal("expected error")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "not Go" {
		t.Fatal("changed source")
	}
}
