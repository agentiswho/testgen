package filesystem

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSafety(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x")
	if err := os.WriteFile(p, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = Write(p, []byte("new"), s); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(p)
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal(info.Mode())
	}
	if err = Write(p, []byte("bad"), s); err == nil {
		t.Fatal("expected concurrent modification error")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "new" {
		t.Fatal(string(b))
	}
	if _, err = Read(dir); err == nil {
		t.Fatal("expected directory error")
	}
	link := filepath.Join(dir, "link")
	if err = os.Symlink(p, link); err == nil {
		if _, err = Read(link); err == nil {
			t.Fatal("expected symlink error")
		}
	}
	matches, _ := filepath.Glob(filepath.Join(dir, ".testgen-*"))
	if len(matches) > 0 {
		t.Fatal(matches)
	}
}
