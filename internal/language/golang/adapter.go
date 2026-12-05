// Package golang implements native Go test scaffolding.
package golang

import (
	"bytes"
	"fmt"
	"github.com/agentiswho/testgen/internal/language"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

type Adapter struct{}

func (Adapter) ID() string           { return "go" }
func (Adapter) Extensions() []string { return []string{".go"} }
func (Adapter) ValidateTarget(p string) error {
	if !strings.HasSuffix(filepath.Base(p), "_test.go") {
		return fmt.Errorf("Go test files must end with \"_test.go\"")
	}
	return nil
}
func validPackage(p string) bool { return token.IsIdentifier(p) && p != "_" }
func packageName(path, explicit string) (string, error) {
	if explicit != "" {
		if !validPackage(explicit) {
			return "", fmt.Errorf("invalid Go package %q", explicit)
		}
		return explicit, nil
	}
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	normal, tests := map[string]bool{}, map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, e.Name()), nil, parser.PackageClauseOnly)
		if err != nil {
			return "", fmt.Errorf("cannot inspect package in %s: %w; supply --package", e.Name(), err)
		}
		if strings.HasSuffix(e.Name(), "_test.go") {
			tests[f.Name.Name] = true
		} else {
			normal[f.Name.Name] = true
		}
	}
	pick := func(m map[string]bool) (string, error) {
		if len(m) > 1 {
			return "", fmt.Errorf("ambiguous packages in %s; supply --package", dir)
		}
		for p := range m {
			if !validPackage(p) {
				return "", fmt.Errorf("invalid package %q; supply --package", p)
			}
			return p, nil
		}
		return "", nil
	}
	if len(normal) > 0 {
		return pick(normal)
	}
	if len(tests) > 0 {
		return pick(tests)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	p := filepath.Base(abs)
	if !validPackage(p) {
		return "", fmt.Errorf("cannot derive valid package from directory %q; supply --package", dir)
	}
	return p, nil
}
func (Adapter) Generate(req language.Request) (language.Result, error) {
	id, err := Normalize(req.TestName)
	if err != nil {
		return language.Result{}, err
	}
	var src []byte
	var f *ast.File
	fs := token.NewFileSet()
	pkg := req.Options["package"]
	if req.FileExists {
		f, err = parser.ParseFile(fs, req.FilePath, req.Source, parser.ParseComments|parser.AllErrors)
		if err != nil {
			return language.Result{}, fmt.Errorf("invalid Go source: %w", err)
		}
		if pkg != "" && (!validPackage(pkg) || pkg != f.Name.Name) {
			return language.Result{}, fmt.Errorf("explicit package %q conflicts with existing package %q", pkg, f.Name.Name)
		}
		pkg = f.Name.Name
		src = append([]byte(nil), req.Source...)
	} else {
		pkg, err = packageName(req.FilePath, pkg)
		if err != nil {
			return language.Result{}, err
		}
		src = []byte("package " + pkg + "\n")
		f, err = parser.ParseFile(fs, req.FilePath, src, parser.ParseComments)
		if err != nil {
			return language.Result{}, err
		}
	}
	if f.Scope.Lookup(id) != nil {
		return language.Result{}, fmt.Errorf("identifier %q already exists in %s", id, req.FilePath)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == id {
			return language.Result{}, fmt.Errorf("test function %q already exists in %s", id, req.FilePath)
		}
	}
	if err = checkDuplicates(req.FilePath, pkg, id, src); err != nil {
		return language.Result{}, err
	}
	alias := "testing"
	found := false
	for _, im := range f.Imports {
		p, e := strconv.Unquote(im.Path.Value)
		if e != nil {
			return language.Result{}, e
		}
		if p == "testing" {
			if found {
				return language.Result{}, fmt.Errorf("multiple testing imports")
			}
			found = true
			if im.Name != nil {
				alias = im.Name.Name
				if alias == "_" || alias == "." {
					return language.Result{}, fmt.Errorf("testing import uses unsupported alias %q", alias)
				}
			}
		}
	}
	if !found {
		if f.Scope.Lookup("testing") != nil {
			return language.Result{}, fmt.Errorf("cannot add testing import: identifier testing is already declared")
		}
		for _, im := range f.Imports {
			if im.Name != nil && im.Name.Name == "testing" {
				return language.Result{}, fmt.Errorf("cannot add testing import: identifier testing is already used by another import")
			}
			if im.Name == nil {
				p, _ := strconv.Unquote(im.Path.Value)
				if filepath.Base(p) == "testing" {
					return language.Result{}, fmt.Errorf("cannot add testing import: another import may use the name testing")
				}
			}
		}
		// A separate declaration preserves existing import blocks and their comments.
		offset := fs.Position(f.Name.End()).Offset
		src = append(append(append([]byte{}, src[:offset]...), []byte("\n\nimport \"testing\"\n")...), src[offset:]...)
	}
	var b strings.Builder
	b.WriteString("\n\n// " + id + " describes: " + singleLine(req.TestName) + "\n")
	if req.Comment != "" {
		b.WriteString("//\n")
		for _, line := range strings.Split(strings.ReplaceAll(req.Comment, "\r\n", "\n"), "\n") {
			b.WriteString("// " + singleLine(line) + "\n")
		}
	}
	b.WriteString("func " + id + "(t *" + alias + ".T) {\n\t// TODO: Implement test.\n\tt.Fatal(\"test not implemented\")\n}\n")
	src = append(src, []byte(b.String())...)
	formatted, err := format.Source(src)
	if err != nil {
		return language.Result{}, fmt.Errorf("cannot format generated Go source: %w", err)
	}
	if _, err = parser.ParseFile(token.NewFileSet(), req.FilePath, formatted, parser.AllErrors); err != nil {
		return language.Result{}, fmt.Errorf("invalid generated Go source: %w", err)
	}
	return language.Result{TestIdentifier: id, Source: formatted}, nil
}
func singleLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || (unicode.IsControl(r) && r != '\t') {
			return ' '
		}
		return r
	}, s)
}

// Compare only unqualified, unconstrained test files: files with tags or OS/architecture suffixes may be mutually exclusive.
func checkDuplicates(path, pkg, id string, src []byte) error {
	base := filepath.Base(path)
	if constrained(base, src) {
		return nil
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() == base || !strings.HasSuffix(e.Name(), "_test.go") || e.IsDir() {
			continue
		}
		p := filepath.Join(filepath.Dir(path), e.Name())
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if constrained(e.Name(), data) {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, data, 0)
		if err != nil {
			continue
		}
		if f.Name.Name != pkg {
			continue
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == id {
				return fmt.Errorf("test function %q already exists in %s", id, p)
			}
		}
	}
	return nil
}
func constrained(name string, src []byte) bool {
	if bytes.Contains(src, []byte("//go:build")) || bytes.Contains(src, []byte("// +build")) {
		return true
	}
	stem := strings.TrimSuffix(name, "_test.go")
	parts := strings.Split(stem, "_")
	known := map[string]bool{"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "illumos": true, "ios": true, "js": true, "linux": true, "netbsd": true, "openbsd": true, "plan9": true, "solaris": true, "wasip1": true, "windows": true, "386": true, "amd64": true, "arm": true, "arm64": true, "loong64": true, "mips": true, "mips64": true, "mips64le": true, "mipsle": true, "ppc64": true, "ppc64le": true, "riscv64": true, "s390x": true, "wasm": true}
	return len(parts) > 1 && known[parts[len(parts)-1]]
}
