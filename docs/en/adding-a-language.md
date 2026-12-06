# Adding a programming language

[User guide](README.md) · [فارسی](../fa/adding-a-language.md) · [How it works](how-it-works.md)

This guide is an implementation brief for a human or coding agent contributing a new adapter to TestGen. Do not add a placeholder adapter or advertise support before it is functional.

## 1. Read before editing

Read [how-it-works.md](how-it-works.md) for the repository map, actual adapter contract, request flow and ownership boundaries. Then read [AGENTS.md](../../AGENTS.md), [CONTRIBUTING.md](../../CONTRIBUTING.md), the [Go reference adapter](../../internal/language/golang/adapter.go), and its tests. Use Go 1.27+. Establish a baseline with `go test -count=1 ./...`. Report any pre-existing failure; do not hide it.

## 2. Define the language contract

Before implementation, document the requested language ID, unique lowercase extensions, native test filename conventions, test framework and discovery command, identifier normalization, imports/setup, comment escaping, duplicate detection and an unconditional failing placeholder. Decide what happens for existing files, unsupported conventions, ambiguous frameworks and malformed source. State toolchain requirements for verifying generated tests. Check the registry for extension conflicts. Do not invent a framework choice when multiple incompatible conventions are possible; raise that design decision.

The adapter must create or append a syntactically valid native scaffold with a human-readable behavior description. It must not infer scenarios, generate real assertions, or create production code. Preserve existing behavior and reject unsafe edits.

## 3. Implement and register

Create a dedicated subpackage such as `internal/language/<language>/` with `adapter.go` and `adapter_test.go`, and separate naming helpers/tests when useful. Implement the exact `language.Adapter` contract described in [How it works](how-it-works.md).

Pseudocode (illustrative, not runnable):

```text
Adapter.ID() -> agreed unique ID
Adapter.Extensions() -> agreed lowercase extensions
Adapter.ValidateTarget(path):
    enforce native test filename conventions
Adapter.Generate(request):
    normalize the scenario name
    if existing file:
        parse request.Source
        preserve declarations, comments and imports
        reject malformed or ambiguous source and duplicate identifiers
    else:
        construct the minimal native test file
    add only required imports / declarations
    encode the behavior as safe comments
    append a discoverable test with an unconditional failure and TODO
    validate resulting source using appropriate tooling
    return Result(identifier, complete source)
```

Never write files inside the adapter. Read context only when necessary. Use standard-library capabilities where practical; justify any dependency. Register the adapter in `internal/cli/cli.go` alongside the existing Go adapter, check errors, and update CLI usage. Do not change the engine, filesystem or registry without demonstrating a real need. If the new language needs additional CLI options or shared extensions, design and test that change explicitly.

## 4. Verify with TDD

Write a failing behavioral test first and observe its failure before implementing the feature. Use temporary directories and deterministic fixtures. Cover:

- Valid/invalid targets, normalized identifiers and escaped multiline comments.
- New files, appending, existing imports and source preservation.
- Duplicate and malformed input rejection without data loss.
- Deterministic output for identical inputs and context.
- Registry selection, incompatible explicit language, conflicts and CLI help.
- Dry-run creates no files/directories; persistence remains in core.
- Real framework discovery and execution: the generated test fails with its placeholder, not a compilation error or zero discovered tests.
- Replacing the placeholder with a valid test can pass; existing tests continue to work.

Run `go fmt ./...`, `go vet ./...`, `go test -count=1 ./...`, `go test -race -count=1 ./...` where supported and `go build ./cmd/testgen`. Run the new framework-specific discovery and execution checks. Report commands and actual results; mark any missing toolchain or skipped verification as a blocker rather than claiming support is complete.

## 5. Document and submit

Update the supported-language list in the root README and both localized user guides. Update both localized skills (`docs/en/SKILL.MD` and `docs/fa/SKILL.MD`) with the actual CLI and framework conventions, and keep `docs/SKILL.md` byte-for-byte identical to the English skill because releases use that path. Update the localized architecture guides if the structure or contract changed.

Open a pull request following [CONTRIBUTING.md](../../CONTRIBUTING.md), describing the framework choice, supported conventions, limitations, new tests and verification evidence. Keep changes scoped to the adapter and demonstrated integration needs. Do not merge, publish a release or claim full support without the required review and evidence.
