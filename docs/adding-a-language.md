# Adding a language

Fork and clone the repository, install Go 1.27+, then run `go test ./...`. Choose a native testing framework and define valid filenames, identifiers, comments and an intentionally failing unimplemented scaffold. The adapter must not generate assertions or production code. Preserve existing source and detect duplicates; validate syntax where practical. Add tests using temporary files, including duplicate, malformed input, safety, determinism and framework discovery cases. Update the support matrix and documentation, explain conventions and compatibility, and open a pull request.

Implement the contract in `internal/language` and register it at the composition root in `internal/cli`. Example skeleton (illustrative only):

```go
type Adapter struct{}
func (Adapter) ID() string { return "example" }
func (Adapter) Extensions() []string { return []string{".example"} }
func (Adapter) ValidateTarget(path string) error { /* validate native test filename */ return nil }
func (Adapter) Generate(req language.Request) (language.Result, error) {
    // Parse req.Source, validate options, detect duplicates, preserve existing
    // content, and return a native, deliberately failing scaffold.
    return language.Result{}, errors.New("implement adapter")
}
```

No adapter should perform writes. Core supplies source and options and handles dry-run and persistence; avoid changing core absent an actual demonstrated need. Update CLI option validation only if the new language requires options.
