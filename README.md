# TestGen

**Define the behavior. Scaffold the test. Implement with confidence.**

[![CI](https://github.com/agentiswho/testgen/actions/workflows/ci.yml/badge.svg)](https://github.com/agentiswho/testgen/actions/workflows/ci.yml)

TestGen turns human-written scenarios into deterministic, native, deliberately failing test scaffolds. Writing these by hand can interrupt test-first work; TestGen separates defining a scenario, creating its scaffold, implementing assertions, and implementing production behavior. It does not inspect existing implementations, generate assertions, or require production functions to exist. There is no AI, network service, or runtime dependency.

## Install

Go 1.27 or newer is required to build; downloaded binaries are standalone. From a source checkout:

```sh
go build -o dist/testgen ./cmd/testgen
./dist/testgen --help
go install ./cmd/testgen
```

Install from the published Go module with `go install github.com/agentiswho/testgen/cmd/testgen@latest` once a version is available. No release is assumed to exist.

When releases are published, download the matching standalone asset and `checksums.txt` from [GitHub Releases](https://github.com/agentiswho/testgen/releases):

| Platform | Asset |
|---|---|
| macOS Apple Silicon | `testgen-darwin-arm64` |
| macOS Intel | `testgen-darwin-amd64` |
| Linux x86-64 | `testgen-linux-amd64` |
| Linux ARM64 | `testgen-linux-arm64` |
| Windows x86-64 | `testgen-windows-amd64.exe` |
| Windows ARM64 | `testgen-windows-arm64.exe` |

On Linux, verify with `sha256sum -c checksums.txt` after downloading all six binaries and `SKILL.md`, or compare `sha256sum <asset>` against its entry. On macOS use `shasum -a 256 <asset>` and compare the digest. Then `chmod +x <asset>` and move it to a directory on `PATH` as `testgen`. On Windows, compare `(Get-FileHash .\testgen-windows-amd64.exe -Algorithm SHA256).Hash` with the corresponding checksum, rename it `testgen.exe`, and place it in a directory on `PATH`. Use the ARM64 filename when applicable.

## Quick start

```sh
# Extension detection; package is inferred or supplied explicitly.
testgen --test 'Reject invalid password' --comment 'Password must contain at least 8 characters.' --package user user_test.go
# Append to the same file.
testgen user_test.go --test 'Reject duplicate email' --comment 'Email addresses must be unique.'
# Multiline description and explicit language.
testgen --lang go --test 'Reject duplicate email' --comment 'Given an existing registered user,
When another user registers with the same email,
Then registration must fail.' internal/user/user_test.go
# Preview without creating directories or modifying files.
testgen --dry-run --package user --test 'Create user' internal/user/new_test.go
```

Example generated source:

```go
package user

import "testing"

// TestRejectInvalidPassword describes: Reject invalid password
//
// Password must contain at least 8 characters.
func TestRejectInvalidPassword(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
```

## CLI reference

`testgen --test NAME [--comment TEXT] [--lang go] [--package NAME] [--dry-run] TARGET_test.go`. Flags may appear before or after the target; `--` ends flag parsing. `--help` and `--version` work without a target. Errors go to stderr; successful messages and dry-run source go to stdout. Exit codes: 0 success, 1 generation or filesystem error, 2 invalid command-line usage.

Go test names capitalize each run of Unicode letters and digits separated by punctuation or whitespace, preserving remaining letter case and acronyms. A valid existing `Test` identifier with an uppercase or non-letter suffix is retained. Names without letters or digits are rejected. Descriptions are line comments; control characters are replaced with spaces.

## Supported languages

| Language | Extension | Status |
|---|---|---|
| Go | `.go` | Supported |
| JavaScript | `.js` | Contributions welcome |
| TypeScript | `.ts` | Contributions welcome |
| Python | `.py` | Contributions welcome |
| Rust | `.rs` | Contributions welcome |
| PHP | `.php` | Contributions welcome |
| Dart | `.dart` | Contributions welcome |
| Java | `.java` | Contributions welcome |

## TDD and AI-assisted work

Requirement → Generate scaffold → Implement assertions → Verify behavioral RED → Implement functionality → Verify GREEN → Refactor.

The placeholder fails because it is unimplemented; this is **not** a verified behavioral RED. Replace it with meaningful assertions and confirm they fail for the intended behavioral reason. A human or project manager can define behavior before an AI agent is given implementation work: human defines behavior → TestGen creates scaffolds → test engineer implements assertions → developer implements behavior → CI verifies the result. AI is optional and is not a dependency.

## AI Agent Skill

The distributable [TestGen agent skill](docs/SKILL.md) guides an AI coding agent through installing and using TestGen to scaffold approved behaviors and follow a test-driven workflow. It separates a deliberately failing placeholder from a verified behavioral RED and respects the scope of the assigned task.

For example, install it in a project's Codex skills directory from the project root:

```sh
(
mkdir -p .agents/skills/testgen
skill_tmp=$(mktemp .agents/skills/testgen/.SKILL.XXXXXX)
trap 'rm -f "$skill_tmp"' EXIT
curl --fail --location --proto '=https' --proto-redir '=https' \
  https://raw.githubusercontent.com/agentiswho/testgen/main/docs/SKILL.md \
  -o "$skill_tmp" && mv "$skill_tmp" .agents/skills/testgen/SKILL.md
)
```

The `main` URL works after the file is pushed to that branch. Other agents may use a different project-specific skills directory; place the file in that agent's supported location. Review downloaded instructions before enabling them. Once a release containing the skill is published, `SKILL.md` is also available as a [release asset](https://github.com/agentiswho/testgen/releases), with an entry in `checksums.txt`. For reproducible updates, choose a trusted release or commit instead of tracking `main`.

When invoked and no suitable executable is available, the skill directs the agent to download the matching standalone binary and checksum manifest from the same official GitHub release, verify the binary, and install it beside `SKILL.md`. This needs network access and a writable skill directory, but no global installation or Go toolchain. Existing suitable installations are not automatically upgraded. A Go toolchain is needed to run Go tests, not to run the downloaded TestGen binary.

Ask the agent to scaffold an approved requirement with the TestGen skill. It generates and checks the placeholder; for an authorized full TDD cycle, the agent then implements assertions, verifies behavioral RED, implements the behavior, and verifies GREEN. To update the skill, review and replace the installed `SKILL.md` with a newer trusted copy using the download command above or a selected release asset. Update the adjacent binary separately when a newer version is needed.

## Architecture and design

The CLI selects a registered adapter via the core engine; adapters validate and return source, and the engine owns persistence. Only the Go adapter is registered. Parsing and formatting use the Go standard library. The registry rejects conflicting IDs and extensions. See [architecture](docs/architecture.md) and [adding a language](docs/adding-a-language.md). Design priorities are deterministic results, native conventions, minimal dependencies, safe edits, and no generated test logic.

## Limitations and troubleshooting

- Go targets must end in `_test.go`. Explicit `--lang` must match the extension. Use `--package` when package detection is ambiguous or the directory name is invalid. Existing targets keep their package and reject a conflicting option.
- Package detection considers Go package declarations in the directory; conflicting platform-specific packages may require `--package`. Build constraints are preserved. Duplicate checking across files is deliberately limited to ordinary unconstrained filenames; tagged or platform-specific combinations require developer review.
- Existing syntax must parse. The adapter rejects dot or blank `testing` imports and conflicting import names. Existing code need not compile, but generated source is syntax-checked rather than type-checked.
- Target symlinks and non-regular files are rejected. Parent directories may resolve through symlinks (including system paths such as macOS `/var`); choose trusted directories. Existing files use a same-directory temporary file and rename, and new files use an exclusive hard link. Filesystems without hard-link support may reject creation. Windows and network filesystems may have different rename/atomicity behavior. Permission bits are preserved where supported, but ownership, ACLs, extended attributes, hard-link identity, and durability across power loss are not guaranteed. Concurrent modifications are checked immediately before replacement, but the check and rename are not atomic: concurrent writers can still race. Avoid concurrent edits to the target.
- Missing parents are created only on a real write. A failed write can leave created directories. Dry-run does not test actual write permission and leaves the filesystem unchanged.

## Development and releases

Run `make check` or `go vet ./...`, `go test -count=1 ./...`, and `go test -race -count=1 ./...`; see [contributing](CONTRIBUTING.md). CI targets `main`; the owner should adjust the branch if necessary. The release workflow validates semantic version tags, builds six binaries, verifies checksums, and publishes a draft after verifying assets. Once license copyright, permissions, and CI are configured, push a tag such as `v0.1.0` to trigger it. Prerelease tags are supported. Release publishing and remote workflows have not been run here.

Licensed under the [MIT License](LICENSE); the repository owner must finalize the copyright notice.
