// Package cli implements command-line parsing and output.
package cli

import (
	"fmt"
	"github.com/agentiswho/testgen/internal/core"
	"github.com/agentiswho/testgen/internal/language"
	"github.com/agentiswho/testgen/internal/language/golang"
	"github.com/agentiswho/testgen/internal/version"
	"io"
	"strings"
)

const usage = `Usage: testgen --test NAME [options] TARGET_test.go

Create or append a deliberately failing test scaffold.

Options:
  --test NAME       Human-readable test name (required)
  --comment TEXT    Behavior description, optionally multiline
  --lang LANGUAGE   Explicit language (currently: go)
  --package NAME    Go package for a new file
  --dry-run         Print generated source without writing
  --version         Print version
  --help            Print this help
`

func Run(args []string, out, errout io.Writer) int {
	var req core.Request
	seen := map[string]bool{}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(arg, "-") {
			positional = append(positional, arg)
			continue
		}
		key, val, has := strings.Cut(arg, "=")
		if key == "--help" || key == "-h" {
			if has {
				fmt.Fprintln(errout, "Error: --help takes no value")
				return 2
			}
			fmt.Fprint(out, usage)
			return 0
		}
		if key == "--version" {
			if has {
				fmt.Fprintln(errout, "Error: --version takes no value")
				return 2
			}
			fmt.Fprintln(out, "testgen", version.Version)
			return 0
		}
		if key != "--test" && key != "--comment" && key != "--lang" && key != "--package" && key != "--dry-run" {
			fmt.Fprintf(errout, "Error: unknown flag %s\n", key)
			return 2
		}
		if seen[key] {
			fmt.Fprintf(errout, "Error: duplicate flag %s\n", key)
			return 2
		}
		seen[key] = true
		if key == "--dry-run" {
			if has {
				fmt.Fprintln(errout, "Error: --dry-run takes no value")
				return 2
			}
			req.DryRun = true
			continue
		}
		if !has {
			i++
			if i >= len(args) || strings.HasPrefix(args[i], "--") {
				fmt.Fprintf(errout, "Error: %s requires a value\n", key)
				return 2
			}
			val = args[i]
		}
		switch key {
		case "--test":
			req.Name = val
		case "--comment":
			req.Comment = val
		case "--lang":
			req.Language = val
		case "--package":
			req.Package = val
		}
	}
	if len(positional) != 1 || strings.TrimSpace(req.Name) == "" {
		fmt.Fprint(errout, "Error: exactly one target and --test NAME are required\n\n"+usage)
		return 2
	}
	req.Path = positional[0]
	r := language.NewRegistry()
	if err := r.Register(golang.Adapter{}); err != nil {
		fmt.Fprintln(errout, "Error:", err)
		return 1
	}
	result, err := (core.Engine{Registry: r}).Generate(req)
	if err != nil {
		fmt.Fprintln(errout, "Error:", err)
		return 1
	}
	if req.DryRun {
		_, _ = out.Write(result.Source)
	} else if result.Created {
		fmt.Fprintf(out, "Created %s in %s\n", result.Identifier, req.Path)
	} else {
		fmt.Fprintf(out, "Added %s to %s\n", result.Identifier, req.Path)
	}
	return 0
}
