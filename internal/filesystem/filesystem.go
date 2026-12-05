// Package filesystem reads and safely replaces target files.
package filesystem

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

type Snapshot struct {
	Data   []byte
	Info   os.FileInfo
	Exists bool
}

func Read(path string) (Snapshot, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return Snapshot{}, fmt.Errorf("target is not a regular file (symbolic links are rejected): %s", path)
	}
	b, err := os.ReadFile(path)
	return Snapshot{b, info, true}, err
}
func Write(path string, data []byte, old Snapshot) error {
	if err := os.MkdirAll(filepath.Dir(path), 0777); err != nil {
		return err
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(path), ".testgen-"+hex.EncodeToString(random[:]))
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0666)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	if old.Exists {
		err = f.Chmod(old.Info.Mode().Perm())
	}
	if err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	now, err := Read(path)
	if err != nil {
		return err
	}
	if old.Exists != now.Exists || (old.Exists && (!os.SameFile(old.Info, now.Info) || !bytes.Equal(old.Data, now.Data) || old.Info.Mode() != now.Info.Mode())) {
		return fmt.Errorf("target changed during generation: %s", path)
	}
	if !old.Exists {
		if err = os.Link(tmp, path); err != nil {
			return fmt.Errorf("create target: %w", err)
		}
		return nil
	}
	if err = os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace target: %w", err)
	}
	return nil
}
