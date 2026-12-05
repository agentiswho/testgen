package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExecutableWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("builds executable")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "testgen")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	build := exec.Command("go", "build", "-o", exe, ".")
	if b, e := build.CombinedOutput(); e != nil {
		t.Fatalf("build: %s: %v", b, e)
	}
	project := filepath.Join(dir, "project")
	if e := os.Mkdir(project, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module example.test/project\n\ngo 1.27\n"), 0644); e != nil {
		t.Fatal(e)
	}
	run := func(args ...string) (string, error) {
		c := exec.Command(exe, args...)
		c.Dir = project
		b, e := c.CombinedOutput()
		return string(b), e
	}
	if b, e := run("--test", "first scenario", "--package", "example", "example_test.go"); e != nil {
		t.Fatal(b, e)
	}
	test := func() (string, error) {
		c := exec.Command("go", "test", "-v", ".")
		c.Dir = project
		b, e := c.CombinedOutput()
		return string(b), e
	}
	b, e := test()
	if e == nil || !strings.Contains(b, "TestFirstScenario") || !strings.Contains(b, "test not implemented") {
		t.Fatalf("unexpected go test: %s %v", b, e)
	}
	if b, e = run("example_test.go", "--test", "second scenario"); e != nil {
		t.Fatal(b, e)
	}
	p := filepath.Join(project, "example_test.go")
	src, _ := os.ReadFile(p)
	if !strings.Contains(string(src), "TestFirstScenario") || !strings.Contains(string(src), "TestSecondScenario") {
		t.Fatal(string(src))
	}
	if b, e = run("--test", "first scenario", "example_test.go"); e == nil {
		t.Fatal("duplicate accepted", b)
	}
	after, _ := os.ReadFile(p)
	if string(src) != string(after) {
		t.Fatal("duplicate modified file")
	}
	fixed := strings.ReplaceAll(string(src), "t.Fatal(\"test not implemented\")", "if 1 + 1 != 2 { t.Fatal(\"bad arithmetic\") }")
	if e = os.WriteFile(p, []byte(fixed), 0644); e != nil {
		t.Fatal(e)
	}
	if b, e = test(); e != nil {
		t.Fatalf("fixed test: %s %v", b, e)
	}
}

func TestReleaseVersionMetadata(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "testgen")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	build := exec.Command("go", "build", "-ldflags", "-X github.com/agentiswho/testgen/internal/version.Version=v1.2.3", "-o", exe, ".")
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %s: %v", b, err)
	}
	b, err := exec.Command(exe, "--version").CombinedOutput()
	if err != nil || strings.TrimSpace(string(b)) != "testgen v1.2.3" {
		t.Fatalf("version: %s: %v", b, err)
	}
}
