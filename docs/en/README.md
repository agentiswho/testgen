# TestGen — User guide

[Repository home](../../README.md) · [فارسی](../fa/README.md) · [Agent skill](SKILL.MD) · [How it works](how-it-works.md) · [Adding a language](adding-a-language.md)

## What is TestGen, and why was it built?

When a coding agent receives an issue, it often has to decide which behaviors deserve tests, write the tests, implement the feature, and verify its own work. If the requirements are vague, the agent may overlook an edge case, invent a business rule, or write tests that simply reflect its implementation. The next agent may repeat the same reasoning.

TestGen is a deterministic, local CLI that helps separate those responsibilities. A test-planning agent analyzes the task, decides which scenarios are needed, and supplies their names, descriptions, and target files to TestGen. The CLI creates native test files or appends functions to existing files. Each scaffold has a description and a deliberate failure, but no implemented test assertions.

The next agent reads the scaffold as a behavior contract. It implements the specified assertions without reconstructing the entire test plan. It still needs to understand the relevant APIs, fixtures and constraints; missing or contradictory requirements must be raised rather than guessed. The tool does not guarantee coverage or correctness of the plan.

TestGen is part of [AgentIsWho](https://github.com/agentiswho), which aims to build better agents and the tools they need to collaborate.

## The workflow

```mermaid
flowchart TD
    R["Issue / requirements"] --> P["Test-planning agent or human"]
    P --> G["TestGen CLI"]
    G --> S["Native test scaffolds: names + behavior + TODO"]
    S --> T["Test implementation agent"]
    T --> RED["Verify behavioral RED"]
    RED --> D["Developer implements behavior"]
    D --> GREEN["Verify GREEN and regressions"]
```

| Role | Responsibility | Output |
| --- | --- | --- |
| Human / test planner | Understand requirements and identify observable scenarios | Approved behavior descriptions |
| TestGen | Turn each supplied scenario into a native scaffold | Test file with deliberate failure |
| Test implementer | Implement setup, action and assertions | Meaningful test and RED evidence, if achievable |
| Developer | Implement behavior without weakening approved tests | Passing behavior and regression tests |
| Reviewer / CI | Check coverage, changes and evidence | Review and verification results |

A scaffold is not a Markdown test plan, nor a complete test implementation. For Go, it is real `*_test.go` source with a function that fails with `t.Fatal("test not implemented")`. A placeholder failure is not proof of behavioral RED; RED must fail because the specified behavior is absent or wrong.

TestGen never invokes an LLM, automatically discovers test scenarios, implements assertions, runs the test suite, or writes production functionality. Its Go adapter reads package declarations and existing tests for structural correctness and duplicate checks, not to infer business behavior. No Go toolchain is required to run a downloaded binary; you need Go to compile or run Go tests.

## Supported languages

Go (language ID `go`, extension `.go`, target suffix `_test.go`) is currently the only registered adapter. Persian and English are documentation languages, not extra programming-language support. To contribute another adapter, see [Adding a language](adding-a-language.md).

## Use TestGen with an agent

1. Download the [English skill](SKILL.MD) or [Persian skill](../fa/SKILL.MD) from a trusted repository revision. Review its instructions.
2. Save it as `SKILL.md` in the agent's supported skills directory. For example:

```text
your-project/
└── .agents/
    └── skills/
        └── testgen/
            └── SKILL.md
```

3. Give the planning agent the issue and relevant context. Invoke the skill explicitly if your harness requires it. The skill locates an existing trusted executable, or installs a checksum-verified binary locally beside the skill if authorized. It does not need global installation.
4. Review the generated files and hand them to the test implementation agent.

Example instruction to a planning agent:

> Use the TestGen skill. Read the issue, acceptance criteria, project instructions, and existing tests. Identify distinct observable behaviors and generate their native test scaffolds with TestGen. Include concrete inputs, expected outcomes and side effects where specified. Do not implement assertions or production code. Report target files, generated identifiers, and any unresolved requirements; stop after verifying the scaffolds.

Example handoff to the test implementation agent:

> Read the supplied test scaffolds as the approved behavior contract. Implement setup and assertions for each named scenario; do not silently change its meaning or add invented requirements. Replace the deliberate placeholder only with a real test. Run the focused tests and report the actual failure or success. Do not implement production behavior unless separately authorized.

Example installation from a reviewed local checkout, in a POSIX shell:

```sh
mkdir -p .agents/skills/testgen
cp /path/to/testgen/docs/en/SKILL.MD .agents/skills/testgen/SKILL.md
```

Replace the source path and destination for your environment. Do not overwrite an existing skill without reviewing the change. The release asset `SKILL.md` is English; the Persian version is available in the repository. Use a reviewed release or commit for reproducible installations.

## Use TestGen without an agent

### Install a standalone binary

Open [GitHub Releases](https://github.com/agentiswho/testgen/releases) and choose a published release. Download the matching binary and `checksums.txt` from that same release.

| Platform | Asset |
| --- | --- |
| macOS Apple Silicon | `testgen-darwin-arm64` |
| macOS Intel | `testgen-darwin-amd64` |
| Linux x86-64 | `testgen-linux-amd64` |
| Linux ARM64 | `testgen-linux-arm64` |
| Windows x86-64 | `testgen-windows-amd64.exe` |
| Windows ARM64 | `testgen-windows-arm64.exe` |

On Linux, calculate the digest using `sha256sum testgen-linux-amd64`; on macOS, use `shasum -a 256 testgen-darwin-arm64`. On Windows PowerShell, use `(Get-FileHash .\testgen-windows-amd64.exe -Algorithm SHA256).Hash`. Substitute the actual filename. Compare the digest to the exact asset entry in `checksums.txt` and stop on a mismatch. A checksum from the same release checks consistency, not independent publisher identity.

On Linux/macOS, after verification:

```sh
# Example for Apple Silicon; substitute your verified asset name.
chmod +x testgen-darwin-arm64
mkdir -p "$HOME/.local/bin"
mv testgen-darwin-arm64 "$HOME/.local/bin/testgen"
# Ensure this directory is on PATH, or use its absolute path.
testgen --version
testgen --help
```

Do not overwrite an existing installation unintentionally. On Windows, rename the verified file to `testgen.exe`, put it in a directory on PATH (or invoke it by absolute path), and run `testgen --version` and `testgen --help`.

Alternatively, build from the source checkout using Go 1.27 or newer:

```sh
go build -o dist/testgen ./cmd/testgen
./dist/testgen --help
go install ./cmd/testgen
```

On Windows use an .exe filename and appropriate path syntax. You can also install from the published Go module using `go install github.com/agentiswho/testgen/cmd/testgen@v0.1.0` or select another trusted published tag.

### Quick start

Run from the root of your target Go project. The following example describes a hypothetical password requirement; use your own project's approved rules.

```sh
# Preview (does not create directories or files).
testgen --dry-run --package auth --test "Reject short password" --comment "Given a password with 7 characters, registration rejects it." internal/auth/password_test.go

# Create the file.
testgen --package auth --test "Reject short password" --comment "Given a password with 7 characters, registration rejects it." internal/auth/password_test.go

# Append a different scenario to the same file.
testgen internal/auth/password_test.go --test "Accept minimum length password" --comment "Given an otherwise valid password with exactly 8 characters, length validation accepts it."
```

The first real command generates:

```go
package auth

import "testing"

// TestRejectShortPassword describes: Reject short password
//
// Given a password with 7 characters, registration rejects it.
func TestRejectShortPassword(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
```

The second real command appends `TestAcceptMinimumLengthPassword`. Repeating an identifier is rejected rather than silently overwriting the test.

If the target is in a compilable Go module, a focused test verifies that the scaffold is discovered and intentionally fails:

```sh
go test -count=1 -run '^TestRejectShortPassword$' ./internal/auth
```

Expect `test not implemented` and a nonzero test exit status. A compilation failure or "no tests to run" does not verify the placeholder. Implement the actual assertion, verify behavioral RED when possible, then implement the behavior, verify GREEN, and run regression tests.

### CLI reference

```text
testgen --test NAME [--comment TEXT] [--lang go] [--package NAME] [--dry-run] TARGET_test.go
```

| Option | Meaning |
| --- | --- |
| `--test NAME` | Required human-readable test name |
| `--comment TEXT` | Optional behavior description; supports multiple lines |
| `--lang LANGUAGE` | Optional explicit adapter ID; currently `go`; must match extension |
| `--package NAME` | Optional Go package for a new file; must agree with an existing file |
| `--dry-run` | Print complete resulting source without writing files or creating directories |
| `--version` | Show installed version; no target required |
| `--help` / `-h` | Show usage; no target required |

Exactly one target and one test name per generation. Flags can occur before or after the path; value flags also accept `--flag=value`. `--` ends flag parsing. Duplicate/unknown flags and missing required arguments are errors. Quote names and descriptions as single shell arguments. Multiline description in a POSIX shell:

```sh
testgen --lang go --test "Reject duplicate email" --comment 'Given an existing registered user,
When another user registers with the same email,
Then registration fails and no additional user is persisted.' --package auth internal/auth/user_test.go
```

Output goes to stdout on success (source for dry-run); errors go to stderr. Exit codes: `0` success, `1` generation or filesystem error, `2` invalid usage.

Go names are normalized by capitalizing runs of Unicode letters/digits and adding `Test`. Remaining case and acronyms are preserved. A valid existing Go test identifier beginning with `Test` and followed by a non-lowercase character is retained. Names with no letters or digits are rejected. Descriptions become line comments, with control characters sanitized (tabs preserved).

### Troubleshooting and limits

- Targets must end in `_test.go`. Use an explicit `--package` if package inference is ambiguous or the directory cannot yield a valid Go identifier. Existing files retain their package; a conflicting option is rejected.
- Existing Go source must parse; it need not compile. Blank/dot imports of `testing` and conflicting import names can be rejected. Generated source is syntax-checked, not type-checked.
- Duplicate detection across files is conservative for build tags and platform-specific suffixes; inspect these cases yourself. Formatting can change even when declarations are preserved.
- Target symlinks/non-regular files are rejected; parent paths can traverse symlinks, so use trusted directories. Avoid simultaneous writers. Replacement checks are not a transactional lock.
- Dry-run does not check write permissions. A failed real write may leave newly created parent directories. Filesystems without hard-link support may reject new file creation. See [How it works](how-it-works.md) for persistence details.
- A generated test file is intentionally unfinished. Do not merge it into a branch requiring a green suite until assertions and behavior are implemented.

## Further reading

[Agent skill](SKILL.MD) · [Architecture](how-it-works.md) · [Add a language](adding-a-language.md) · [Contributing](../../CONTRIBUTING.md) · [License](../../LICENSE)
