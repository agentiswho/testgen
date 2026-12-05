// Package core coordinates validation, generation and persistence.
package core

import (
	"fmt"
	"github.com/agentiswho/testgen/internal/filesystem"
	"github.com/agentiswho/testgen/internal/language"
	"strings"
)

type Engine struct{ Registry *language.Registry }
type Request struct {
	Path, Name, Comment, Language, Package string
	DryRun                                 bool
}
type Result struct {
	Identifier string
	Source     []byte
	Created    bool
}

func (e Engine) Generate(req Request) (Result, error) {
	if strings.TrimSpace(req.Path) == "" || strings.TrimSpace(req.Name) == "" {
		return Result{}, fmt.Errorf("target path and test name are required")
	}
	a, err := e.Registry.Select(req.Path, req.Language)
	if err != nil {
		return Result{}, err
	}
	if err = a.ValidateTarget(req.Path); err != nil {
		return Result{}, err
	}
	if req.Package != "" && a.ID() != "go" {
		return Result{}, fmt.Errorf("--package is only supported for Go")
	}
	old, err := filesystem.Read(req.Path)
	if err != nil {
		return Result{}, err
	}
	res, err := a.Generate(language.Request{FilePath: req.Path, TestName: req.Name, Comment: req.Comment, Options: map[string]string{"package": req.Package}, Source: old.Data, FileExists: old.Exists})
	if err != nil {
		return Result{}, err
	}
	if !req.DryRun {
		if err = filesystem.Write(req.Path, res.Source, old); err != nil {
			return Result{}, err
		}
	}
	return Result{res.TestIdentifier, res.Source, !old.Exists}, nil
}
