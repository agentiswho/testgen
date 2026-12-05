package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	var out, errout bytes.Buffer
	p := filepath.Join(t.TempDir(), "x_test.go")
	if c := Run([]string{"--test", "hello", "--package", "demo", p}, &out, &errout); c != 0 {
		t.Fatalf("%d %s", c, errout.String())
	}
	if !strings.Contains(out.String(), "Created TestHello") {
		t.Fatal(out.String())
	}
	out.Reset()
	errout.Reset()
	if c := Run([]string{p, "--test", "again"}, &out, &errout); c != 0 || !strings.Contains(out.String(), "Added TestAgain") {
		t.Fatalf("%d %s %s", c, out.String(), errout.String())
	}
	out.Reset()
	errout.Reset()
	if c := Run([]string{"--unknown"}, &out, &errout); c != 2 || errout.Len() == 0 {
		t.Fatal(c)
	}
	out.Reset()
	errout.Reset()
	if c := Run([]string{"--version"}, &out, &errout); c != 0 || !strings.Contains(out.String(), "testgen ") {
		t.Fatal(c, out.String())
	}
}

func TestUsageAndDryRun(t *testing.T) {
	for _, tc := range []struct {
		args   []string
		code   int
		output string
		stderr bool
	}{
		{[]string{"--help"}, 0, "Usage:", false}, {[]string{}, 2, "required", true}, {[]string{"--test"}, 2, "requires a value", true}, {[]string{"--test", "x", "x.py"}, 1, "Supported languages", true}, {[]string{"--lang", "go", "--test", "x", "x.py"}, 1, "incompatible", true},
	} {
		var out, er bytes.Buffer
		got := Run(tc.args, &out, &er)
		text := out.String()
		if tc.stderr {
			text = er.String()
		}
		if got != tc.code || !strings.Contains(text, tc.output) {
			t.Fatalf("%v: code %d stdout %q stderr %q", tc.args, got, out.String(), er.String())
		}
	}
	p := filepath.Join(t.TempDir(), "missing", "x_test.go")
	var out, er bytes.Buffer
	if c := Run([]string{"--dry-run", "--package", "demo", "--test", "example", p}, &out, &er); c != 0 || !strings.Contains(out.String(), "func TestExample") {
		t.Fatal(c, out.String(), er.String())
	}
	if _, err := os.Stat(filepath.Dir(p)); !os.IsNotExist(err) {
		t.Fatal("dry run created a directory")
	}
}
