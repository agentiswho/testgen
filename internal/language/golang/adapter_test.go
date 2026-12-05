package golang

import (
	"github.com/agentiswho/testgen/internal/language"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdapterImportsAndPackages(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x_test.go")
	a := Adapter{}
	for _, tc := range []struct{ source, want string }{{"package foo\nimport testpkg \"testing\"\nfunc TestExisting(t *testpkg.T) {}\n", "t *testpkg.T"}, {"package foo\nimport (\"fmt\")\nvar _ = fmt.Sprint\n", "import \"testing\""}} {
		r, e := a.Generate(language.Request{FilePath: p, TestName: "new case", Source: []byte(tc.source), FileExists: true})
		if e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(string(r.Source), tc.want) {
			t.Fatal(string(r.Source))
		}
		if _, e = parser.ParseFile(token.NewFileSet(), p, r.Source, parser.AllErrors); e != nil {
			t.Fatal(e)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "foo.go"), []byte("package auth\n"), 0600)
	r, e := a.Generate(language.Request{FilePath: p, TestName: "case"})
	if e != nil || !strings.HasPrefix(string(r.Source), "package auth") {
		t.Fatal(string(r.Source), e)
	}
	_, e = a.Generate(language.Request{FilePath: p, TestName: "case", FileExists: true, Source: []byte("package foo\n"), Options: map[string]string{"package": "bar"}})
	if e == nil {
		t.Fatal("expected conflict")
	}
}
func TestAdapterRejects(t *testing.T) {
	a := Adapter{}
	if a.ValidateTarget("x.go") == nil {
		t.Fatal("expected filename error")
	}
	for _, src := range []string{"invalid source", "package p\nimport _ \"testing\"\n"} {
		if _, err := a.Generate(language.Request{FilePath: "x_test.go", TestName: "case", Source: []byte(src), FileExists: true}); err == nil {
			t.Fatalf("expected error for %s", src)
		}
	}
}
func TestImportNameConflict(t *testing.T) {
	a := Adapter{}
	_, err := a.Generate(language.Request{FilePath: "x_test.go", TestName: "case", FileExists: true, Source: []byte("package p\nvar testing = 1\n")})
	if err == nil {
		t.Fatal("expected import name conflict")
	}
}
func TestRejectsConflictingTopLevelDeclaration(t *testing.T) {
	_, err := (Adapter{}).Generate(language.Request{FilePath: "x_test.go", TestName: "case", FileExists: true, Source: []byte("package p\nvar TestCase = 1\n")})
	if err == nil {
		t.Fatal("expected conflicting declaration error")
	}
}

func TestPackageAmbiguityAndDuplicateFiles(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "new_test.go")
	a := Adapter{}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package first\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.go"), []byte("package second\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Generate(language.Request{FilePath: target, TestName: "scenario"}); err == nil {
		t.Fatal("expected ambiguous package error")
	}
	if err := os.WriteFile(filepath.Join(dir, "prior_test.go"), []byte("package first\nfunc TestScenario() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	req := language.Request{FilePath: target, TestName: "scenario", Options: map[string]string{"package": "first"}}
	if _, err := a.Generate(req); err == nil {
		t.Fatal("expected duplicate in another file")
	}
	if err := os.WriteFile(filepath.Join(dir, "prior_test.go"), []byte("//go:build special\n\npackage first\nfunc TestScenario() {}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Generate(req); err != nil {
		t.Fatalf("tagged file must not cause false conflict: %v", err)
	}
}
