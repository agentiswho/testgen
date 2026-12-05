package language

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

type Registry struct {
	ids        map[string]Adapter
	extensions map[string]Adapter
}

func NewRegistry() *Registry { return &Registry{map[string]Adapter{}, map[string]Adapter{}} }
func (r *Registry) Register(a Adapter) error {
	id := a.ID()
	if id == "" || r.ids[id] != nil {
		return fmt.Errorf("duplicate or empty language ID %q", id)
	}
	exts := a.Extensions()
	if len(exts) == 0 {
		return fmt.Errorf("language %q has no extensions", id)
	}
	seen := map[string]bool{}
	for _, e := range exts {
		if !strings.HasPrefix(e, ".") || e != strings.ToLower(e) || r.extensions[e] != nil || seen[e] {
			return fmt.Errorf("invalid or conflicting extension %q", e)
		}
		seen[e] = true
	}
	r.ids[id] = a
	for _, e := range exts {
		r.extensions[e] = a
	}
	return nil
}
func (r *Registry) Supported() string {
	var s []string
	for id, a := range r.ids {
		s = append(s, fmt.Sprintf("  %s (%s)", id, strings.Join(a.Extensions(), ", ")))
	}
	sort.Strings(s)
	return strings.Join(s, "\n")
}
func (r *Registry) Select(path, id string) (Adapter, error) {
	a := r.extensions[strings.ToLower(filepath.Ext(path))]
	if id != "" {
		selected := r.ids[id]
		if selected == nil {
			return nil, fmt.Errorf("unsupported language %q.\n\nSupported languages:\n%s", id, r.Supported())
		}
		if a != selected {
			return nil, fmt.Errorf("language %q is incompatible with file %q", id, path)
		}
		return selected, nil
	}
	if a == nil {
		return nil, fmt.Errorf("unsupported language for file %q.\n\nSupported languages:\n%s", path, r.Supported())
	}
	return a, nil
}
