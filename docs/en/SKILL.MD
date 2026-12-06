---
name: testgen
description: Use TestGen to create or append native test scaffolds from requirements for a test-planning-to-test-implementation handoff. Use when asked to define test scenarios, scaffold tests, begin test-driven development (TDD), or prepare test-first tasks. Currently supports Go (_test.go files); install a verified local executable beside this skill if TestGen is unavailable.
---

# TestGen

TestGen is a deterministic CLI for generating native test scaffolding from human-readable test names and behavioral descriptions. It does not choose scenarios, generate assertions, run tests, or write production application code.

Your default role when asked to plan or scaffold tests is the test-planning agent: analyze the issue and acceptance criteria, identify observable behaviors, invoke TestGen for each scenario, and hand off the generated native test files. Stop before implementing assertions or production code. The next agent implements the described behavior in tests; it must not silently reinterpret the contract. Only perform a broader TDD cycle when explicitly assigned.

Save this skill as `SKILL.md` in your harness's supported skill directory (the localized repository filenames are `SKILL.MD`).

## 1. Locate TestGen

Resolve the directory containing this `SKILL.md` from its actual loaded location. Do not assume the current working directory is the skill directory. Use the following order:

1. A trusted usable executable named `testgen` (`testgen.exe` on Windows) directly beside this `SKILL.md`.
2. A trusted `testgen` executable already available on `PATH`.
3. Install a verified binary from official GitHub Releases into the directory containing this `SKILL.md`, following the bootstrap procedure below.

Verify the trusted executable with `--version` and `--help` (using its actual path). Check that it supports the requested options. Never run an untrusted executable merely because its filename matches. Invoke the resolved absolute path whenever possible; keep the target project's working directory. Running a distributed binary requires no global installation, `sudo`, PATH modification, Go toolchain, or additional testing framework.

If installation is prohibited, the skill directory is read-only, or network access and a suitable executable are unavailable, report the blocker. Do not silently substitute handwritten scaffolding or claim TestGen was used.

## 2. Install a missing executable

Official source only: `agentiswho/testgen`.

- Releases: https://github.com/agentiswho/testgen/releases
- Latest stable release metadata: https://api.github.com/repos/agentiswho/testgen/releases/latest

Use the project's approved tag if specified. Otherwise resolve the latest stable GitHub release once and use its exact tag for both executable and checksum manifest. Never mix releases or automatically upgrade a usable installation. Do not search for similarly named tools or unofficial mirrors.

Detect the OS and CPU architecture of the actual shell execution environment, not the user's browser or client.

| OS | CPU | Release asset | Local filename |
| --- | --- | --- | --- |
| Linux | x86_64 / amd64 | `testgen-linux-amd64` | `testgen` |
| Linux | aarch64 / arm64 | `testgen-linux-arm64` | `testgen` |
| macOS | x86_64 / amd64 | `testgen-darwin-amd64` | `testgen` |
| macOS | aarch64 / arm64 | `testgen-darwin-arm64` | `testgen` |
| Windows | AMD64 / x64 | `testgen-windows-amd64.exe` | `testgen.exe` |
| Windows | ARM64 | `testgen-windows-arm64.exe` | `testgen.exe` |

Stop and report unsupported OS or architecture. Do not silently build from source.

### Download and verify

1. Confirm the skill directory exists and is writable, and network access and installation are permitted. Do not bypass sandbox or approval requirements.
2. Resolve the exact tag from trusted GitHub release metadata. Reject malformed tags, drafts, and unexpected prereleases when selecting a stable release.
3. Download the matching asset and `checksums.txt` from that release into a private temporary directory. Use HTTPS, fail on HTTP errors, and restrict redirects to HTTPS. Check each redirect target against trusted GitHub-controlled release asset hosts before following it; never forward credentials to redirected hosts. Abort on unexpected hosts.
4. Require exactly one valid entry for the exact asset in `checksums.txt`: a 64-character hexadecimal digest, two spaces, then the bare filename. Other assets do not need to be downloaded.
5. Calculate SHA-256 and compare with the expected digest. Abort and remove temporary files on missing, malformed, ambiguous or mismatched checksums. Never execute an unverified download.
6. On Linux/macOS, make the verified file executable (e.g. `chmod 0755`). On Windows, preserve `.exe`.
7. Install it beside `SKILL.md` under the local filename in the table. Do not overwrite an existing file or symlink without authorization. Use a safe same-filesystem move or exclusive creation to avoid partial installations.
8. Run `--version` and `--help`; verify the version matches the release and the required CLI options exist. On failure, remove only the newly installed binary and report the failure.
9. Clean up temporary files. Report the installed version and path where relevant.

Expected release URLs:

```text
https://github.com/agentiswho/testgen/releases/download/<tag>/<asset>
https://github.com/agentiswho/testgen/releases/download/<tag>/checksums.txt
```

Encode the tag as a URL path segment or use the validated URL from release metadata, especially if the tag contains `+`. Use the environment's available HTTP and SHA-256 utilities, such as curl and sha256sum on Linux, curl and shasum -a 256 on macOS, or Invoke-WebRequest and Get-FileHash -Algorithm SHA256 on Windows PowerShell. GitHub CLI may be used if available. Do not install extra utilities solely to bootstrap TestGen without authorization.

A checksum downloaded from the same release detects corruption or mismatch; it is not independent proof of publisher identity. Respect stronger project requirements, such as pinned digests or verified release attestations.

Expected local layout:

```text
<project's skill directory>/testgen/
├── SKILL.md
└── testgen         # Windows: testgen.exe
```

Treat the binary as a local generated dependency. Do not commit it unless explicitly requested. Do not modify `.gitignore` or unrelated files solely for installation without authorization.

## 3. Identify the target and behavior

- Read applicable project instructions (`AGENTS.md` or equivalent), issue, acceptance criteria, relevant requirements, existing tests and package conventions.
- Identify the actual test file path. Reuse existing test files where appropriate; do not invent an unrelated package structure.
- Derive names and descriptions from approved requirements. Consider normal behavior, boundaries, invalid inputs and relevant side effects only where justified by the task. Record unresolved requirements rather than guessing. Preserve expected behavior; do not invent business rules or silently expand scope.
- Prefer one meaningful observable behavior per test. Include inputs, expected outcomes, error conditions and constraints when known.
- Inspect existing tests to avoid duplicates. Do not modify valid tests merely to fit a new scaffold.

Only Go is currently registered. Use `_test.go` targets. If another language is requested, report the limitation instead of pretending it is supported.

## 4. Use TestGen

Examples use `testgen` as shorthand for the resolved executable. Run commands from the target project's working directory or pass absolute paths. Pass names/descriptions as individual properly escaped arguments; never use `eval` or interpolate untrusted text into executable shell code.

### Create or append a test

```sh
testgen --test "Reject invalid password" --comment "Password must contain at least 8 characters." internal/auth/password_test.go
```

Running again with a different name appends a scaffold to the same file.

### Explicit language (optional)

```sh
testgen --lang go --test "Reject duplicate email" --comment "Registration must reject an email address that already exists." internal/auth/user_test.go
```

Normally omit `--lang`. It must agree with the target extension. Available options are `--test`, `--comment`, `--lang`, `--package`, `--dry-run`, `--version`, and `--help`; `--test` and a target path are required for generation.

### Explicit Go package (when necessary)

```sh
testgen --lang go --package auth --test "Reject expired token" internal/auth/token_test.go
```

Prefer automatic package detection when unambiguous. Use `--package` only when the package is known and explicit selection is needed. Never guess between an internal package and an external `_test` package.

### Multiline behavioral description

```sh
testgen --test "Reject duplicate email" --comment 'Given: a registered user with an existing email address.
When: another user attempts to register with the same email address.
Then: registration fails with a duplicate email error.
And: no additional user is persisted.' internal/auth/user_test.go
```

### Preview without writing

```sh
testgen --dry-run --test "Reject invalid password" --comment "Password must contain at least 8 characters." internal/auth/password_test.go
```

Use dry-run for uncertain changes, formatting inspection or preview requests. Do not claim files were modified after a dry-run.

### Expected generated scaffold

The exact formatting depends on the installed release:

```go
package auth

import "testing"

// TestRejectInvalidPassword describes: Reject invalid password
//
// Password must contain at least 8 characters.
func TestRejectInvalidPassword(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
```

The deliberate failure marks unfinished work, not proof of behavioral RED.

## 5. Verify scaffolding changes

1. Check the command's exit status. Nonzero means failed generation even if output was printed.
2. Read the file or diff; verify the exact test name, description, package, imports and failing placeholder.
3. Confirm existing behavior and unrelated files are preserved. Formatting-only changes may occur.
4. Generate multiple scenarios sequentially and stop on unexpected failure. Never write concurrently to one file.
5. Investigate errors. Do not remove tests, overwrite files, change packages or disable safeguards just to force success.

If scaffold execution verification is requested and the Go project can build, run a focused test with the actual package and generated identifier:

```sh
go test -count=1 -run '^TestRejectInvalidPassword$' ./internal/auth
```

Confirm Go actually discovers and runs the test and the failure is `test not implemented`. A passing command with no matching tests or a compilation failure is not verified scaffold execution. Report these separately. Without a Go toolchain or compilable project, generation may still succeed; report that runtime verification was unavailable.

## 6. TDD workflow and task boundaries

Respect the assigned scope; a scaffold request is not permission to implement assertions or application code.

| Assigned task | Required action | Stop when |
| --- | --- | --- |
| Plan/scaffold tests | Generate named placeholders using TestGen; inspect changes | Scaffolds exist and are verified as far as possible |
| Implement tests | Replace approved placeholders with meaningful assertions | Behavioral RED is verified, or a blocker is reported |
| Implement functionality | Use approved tests as behavior contract | Intended tests pass without weakening them |
| Full TDD cycle | Scaffold, assertions, RED, implementation, GREEN, refactor | Requested behavior and regression tests verified |

For an explicitly authorized full cycle: define approved behavior, generate scaffolds, replace placeholders with meaningful assertions, and run tests to verify failure for the intended behavioral reason. A temporary compile failure while defining the public API is not enough for behavioral RED. Implement the minimum production code, verify GREEN, refactor only as needed and run relevant regression tests and the complete suite when appropriate and feasible.

If the assertion passes immediately, investigate whether the behavior already exists or the test is ineffective. Do not manufacture a failure or claim RED was observed. Never remove/skip tests, weaken assertions, hide failures or introduce unrelated features to pass the suite. Follow project verification commands; otherwise consider `go test -count=1 ./...` and `go vet ./...` for completed Go implementation work.

## 7. Report and hand off

Provide a concise, evidence-based report:

- TestGen version and path, and whether installation was needed, where relevant.
- Issue or requirement reference when available, target files, exact generated identifiers and approved behaviors.
- Actual generation, inspection and execution results (only actions performed).
- Remaining TODOs, intentional failures, unexpected failures, unresolved assumptions or blockers.
- Next TDD step, without performing it unless authorized.

The native scaffold is the source of the approved test behavior. The handoff report indexes those files and records evidence, not additional invented tests. Distinguish `scaffold created`, `assertions implemented`, `behavioral RED verified` and `GREEN verified`. Never present placeholder failure as a completed behavioral test.

## 8. Restrictions

- Do not replace TestGen with AI-generated scaffolding without permission.
- Do not implement assertions or production code during a scaffold-only task.
- Do not download or execute unknown binaries, bypass checksums, permissions or project security policies.
- Do not modify unrelated files, commit, push or publish unless authorized.
- Do not invent supported languages, CLI options, installed versions or execution results.
