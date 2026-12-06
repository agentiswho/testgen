# How TestGen works

[User guide](README.md) · [فارسی](../fa/how-it-works.md) · [Adding a language](adding-a-language.md)

This describes the current implementation, not a proposed plugin system. TestGen is a Go 1.27 module using the standard library. The CLI is the composition root; adapters are registered explicitly, not discovered dynamically.

## Repository map

```text
testgen/
├── cmd/testgen/
│   ├── main.go                  # executable entry point
│   └── e2e_test.go              # real binary and test runner checks
├── internal/
│   ├── cli/                     # CLI parsing and composition
│   │   ├── cli.go
│   │   └── cli_test.go
│   ├── core/                    # orchestration
│   │   ├── core.go
│   │   └── core_test.go
│   ├── filesystem/              # target snapshot and persistence
│   │   ├── filesystem.go
│   │   └── filesystem_test.go
│   ├── language/
│   │   ├── language.go          # adapter contract
│   │   ├── registry.go          # ID/extension selection
│   │   ├── registry_test.go
│   │   └── golang/
│   │       ├── adapter.go       # Go source generation and validation
│   │       ├── adapter_test.go
│   │       ├── naming.go        # Go identifier normalization
│   │       └── naming_test.go
│   └── version/version.go       # version metadata
├── docs/{en,fa}/                 # localized documentation and skills
├── .github/workflows/           # CI and release
├── AGENTS.md                    # repository agent instructions
├── CONTRIBUTING.md
├── Makefile
└── go.mod
```

Unit tests live beside the components. `docs/SKILL.md` is a compatibility copy of the English skill used by the existing release workflow; old architecture and language guide paths point to the localized documentation.

## Dependency and execution flow

```mermaid
flowchart TD
    M["cmd/testgen/main.go"] --> C["internal/cli.Run"]
    C --> R["language.Registry (Go registered)"]
    C --> E["core.Engine.Generate"]
    E --> R
    E --> F["filesystem.Read"]
    E --> A["Selected Adapter.Generate"]
    A --> G["Go parser / AST / formatter"]
    E --> W{"Dry-run?"}
    W -->|Yes| O["Return source to CLI/stdout"]
    W -->|No| P["filesystem.Write"]
    P --> O2["Return Created/Added to CLI"]
```

### Entry point and CLI

[main.go](../../cmd/testgen/main.go) calls `cli.Run(os.Args[1:], os.Stdout, os.Stderr)` and exits with its return code.

[cli.go](../../internal/cli/cli.go) parses flags and the single target into `core.Request`. It handles help/version, argument validation and output formatting. After parsing, it constructs a fresh `language.Registry` and explicitly registers `golang.Adapter{}`. Errors in usage return 2; errors in generation or registration return 1. Success returns 0. Dry-run prints complete source, while a write reports the test identifier and path.

### Core engine

[core.go](../../internal/core/core.go) defines `Request` (path, name, comment, language, package, dry-run) and `Result` (identifier, source, created). `Engine.Generate` owns the operation. In simplified pseudocode:

```text
generate(request):
    require nonblank path and name
    adapter = registry.select(path, explicit language)
    adapter.validate_target(path)
    reject package option unless adapter ID is "go"
    old = filesystem.read(path)
    generated = adapter.generate(
        path, name, comment, package option, old.data, old.exists
    )
    if not dry_run:
        filesystem.write(path, generated.source, old)
    return identifier, complete source, created = not old.exists
```

At every failed step, return the error; never proceed to persistence after a failed generation. Core does not implement language-specific naming or source editing. The currently exposed package option is Go-specific; the options map is not an arbitrary user-facing flag mechanism.

### Adapter contract and registry

[language.go](../../internal/language/language.go) defines the actual interface:

```go
type Adapter interface {
    ID() string
    Extensions() []string
    ValidateTarget(string) error
    Generate(Request) (Result, error)
}
```

`language.Request` contains `FilePath, TestName, Comment string`, `Options map[string]string`, `Source []byte`, and `FileExists bool`. `language.Result` contains `TestIdentifier string` and `Source []byte`. Return the entire new file content, not a patch. An adapter may read contextual files when necessary (Go reads neighboring files); it must never write the target or any other files.

[registry.go](../../internal/language/registry.go) indexes adapters by unique ID and extension. Registration rejects empty/duplicate IDs, missing extensions, extensions without a dot, non-lowercase extensions, and collisions. Selection uses the lowercased final extension; an explicit ID must exist and match that extension. The supported list is sorted. There is no dynamic loading or framework autodetection. One extension maps to one adapter, so languages sharing extensions or requiring multiple frameworks need an explicit design decision before changes to the registry.

### Go adapter

[adapter.go](../../internal/language/golang/adapter.go) implements the reference adapter and [naming.go](../../internal/language/golang/naming.go) implements `Normalize`.

1. `ValidateTarget` accepts filenames ending in `_test.go`.
2. `Normalize` preserves valid existing Go test identifiers where appropriate, otherwise turns runs of letters/digits into a `Test...` name.
3. For an existing target, `parser.ParseFile` reads the supplied snapshot, preserving comments and package; conflicting explicit packages are rejected. For a new file, `packageName` validates the explicit package or derives it from neighboring ordinary Go files, then neighboring test packages, then the directory name. Ambiguity or invalid names are errors.
4. Check the target's top-level scope and function declarations for conflicts. `checkDuplicates` also checks ordinary unconstrained test files of the same package; tagged or platform-specific files are excluded, and unparseable neighboring files are skipped in this check. It is not a full build-aware duplicate analysis.
5. Find the `testing` import; reuse a valid alias or add a separate import after the package declaration. Reject blank/dot aliases, multiple testing imports and conflicting identifiers where detected.
6. Sanitize the human-readable name and comment lines with `singleLine`, and append the native function with a TODO and `t.Fatal("test not implemented")`. No setup, assertions, mocks or production code are invented.
7. Run `go/format.Source` and parse the result again. Return complete formatted source and the identifier. Syntax validity is checked, not compilation or type correctness.

### Filesystem

[filesystem.go](../../internal/filesystem/filesystem.go) owns all target writes.

- `Read` uses `os.Lstat`, returns an absent snapshot when the path does not exist, rejects symlinks and other non-regular targets, and captures bytes and file information for an existing file.
- `Write` creates missing parents, opens a randomly named same-directory temporary file exclusively, preserves existing permission bits when applicable, writes, syncs and closes it.
- Re-read the destination and compare existence, identity, bytes and mode with the earlier snapshot. Return an error if it changed.
- For a new file, use `os.Link` to create the target without overwriting an existing entry; for an existing file, use `os.Rename` to replace it. Defer temporary-file removal.

These are safeguards, not a complete security boundary or transaction. Parent symlinks can be followed; use trusted paths. There is a race between the final check and rename. Avoid concurrent writers. Hard-link support is needed for new files; rename and atomicity vary across platforms/filesystems. Permission bits are preserved where supported, but ownership, ACLs, extended attributes, hard-link identity, and crash durability are not guaranteed. A failed real write can leave newly created directories. Dry-run still reads and generates but skips `Write`, so it does not exercise write permissions.

## Tests, versioning and release

- [CLI tests](../../internal/cli/cli_test.go): create/append output, invalid usage, unsupported language, dry-run with no directory creation.
- [Core tests](../../internal/core/core_test.go): create/append, duplicate rejection without modifying source, malformed input and dry-run.
- [Registry tests](../../internal/language/registry_test.go), [adapter tests](../../internal/language/golang/adapter_test.go) and [naming tests](../../internal/language/golang/naming_test.go): selection/conflicts, Go packages/imports and naming.
- [Filesystem tests](../../internal/filesystem/filesystem_test.go): permissions, stale snapshot, symlinks/non-regular paths and temporary cleanup.
- [End-to-end tests](../../cmd/testgen/e2e_test.go): build and run the actual binary, check placeholder failure, append and duplicate safety, replace placeholders with executable assertions and check success, verify injected version metadata.

From the source checkout with Go 1.27+:

```sh
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build ./cmd/testgen
```

`make check` runs vet, tests, race tests and a formatting check. [CI](../../.github/workflows/ci.yml) runs checks on Linux, macOS and Windows. [version.go](../../internal/version/version.go) contains build metadata; the [release workflow](../../.github/workflows/release.yml) validates tags, builds six standalone binaries with version/commit injected via linker flags, copies the English skill as `SKILL.md`, verifies checksums, creates a draft release, verifies asset names and publishes it.

## Extension boundary

A new language belongs in a dedicated subpackage under `internal/language/`, implements the same adapter contract, and is explicitly registered in the CLI. Keep syntax and framework conventions there. Keep persistence and dry-run in core/filesystem. Only change shared layers for a demonstrated need. Follow the [implementation guide](adding-a-language.md) for the concrete contribution checklist.
