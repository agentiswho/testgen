---
name: testgen
description: Use TestGen's own trusted baseline executable to generate native Go test scaffolds inside this repository, then hand the scaffolds to the test engineer. Use before implementing new observable behavior or regression fixes in TestGen. Does not implement assertions or production code.
---

# TestGen — repository dogfooding skill

This is the repository-specific skill for `agentiswho/testgen`. It is the only project-specific skill. The public skill at [docs/en/SKILL.MD](../../../docs/en/SKILL.MD) explains standalone distribution and checksum-verified installation for other projects. This local skill prefers a source-built **trusted baseline** of this repository, not an arbitrary PATH executable or unreviewed download. Keep it aligned with the actual CLI and public skill when they change.

The senior engineer uses this skill to turn approved test scenarios into real native test files. The test engineer implements the actual assertions. Generating a scaffold, executing its intentional failure, verifying behavioral RED and verifying GREEN are different events.

## 1. Resolve a trusted baseline binary

Before modifying production behavior, inspect the repository root, actual base revision, dirty files, Go version and permissions. Do not reset or discard user work. Use Go 1.27+ (`go.mod`). Build from a trusted pre-feature revision. Never build/execute arbitrary PR code with credentials or secrets. If the working tree is not a trusted clean baseline, use a separate detached worktree at the approved base SHA or an already approved baseline artifact. Record which revision generated the binary. Do not accidentally build the candidate while trying to establish RED.

Example POSIX commands from a trusted clean baseline checkout (choose a unique, unused filename and ensure no existing file/symlink would be overwritten):

```sh
git rev-parse HEAD
git status --porcelain
go version
mkdir -p dist
# Execute the build only if dist/testgen-baseline is an unused path.
go build -o "$PWD/dist/testgen-baseline" ./cmd/testgen
"$PWD/dist/testgen-baseline" --version
"$PWD/dist/testgen-baseline" --help
```

Check every command's actual status; do not proceed on a failed build or missing flags. On Windows use the appropriate absolute path and `.exe` filename (e.g. `dist/testgen-baseline.exe`). If building in a separate worktree, keep the resolved absolute binary path and use it from the real task checkout; do not run the generation command in the baseline worktree. Record the base commit, executable path, version and (when useful) a digest using available facilities. `dist/` is already ignored by the repository. Never commit generated binaries. Use a separate output path for the post-change candidate; do not overwrite the baseline executable with the candidate.

If source build is unavailable and an owner-approved official release is a suitable baseline, use the public skill's same-release checksum verification procedure and record the exact tag and asset. Do not automatically fetch the latest version or upgrade. If no approved binary is usable, report `BLOCKED`. Never silently handwrite a scaffold or claim TestGen ran. Any manual fallback requires an explicit exception and a recorded reason.

## 2. Plan the scenario (senior only)

Read the task and acceptance criteria, existing tests, actual target package and relevant source. Identify a distinct observable behavior. Consider normal use, invalid/boundary inputs and important side effects where justified. Do not invent a requirement. Existing tests may already cover the behavior: reuse them when appropriate and record that decision. Documentation-only tasks need appropriate checks, not fabricated Go tests.

Use descriptive English test names/comments for portable technical collaboration. The behavior description must give the test engineer enough information to implement assertions without re-planning: Given (initial state and inputs), When (action), Then (expected result/error), And (protected state/side effects when relevant). Include constraints from the approved requirement. Use a real path and known package, not an invented path. Check for duplicates first.

## 3. Generate one scaffold at a time

Only the current registered Go adapter is supported; target files end in `_test.go`. Invoke the resolved baseline binary using its absolute path, from the actual task checkout. Use separate quoted arguments, never `eval`. The CLI accepts `--test`, `--comment`, `--lang go`, `--package`, `--dry-run`, `--version`, and `--help`; one target and one test name per generation. Prefer package inference where unambiguous; for an external Go test package, use its actual name. Do not guess.

Illustrative scenario in TestGen itself (only generate if this behavior is actually assigned and not already adequately tested):

```sh
# Substitute your resolved baseline executable path.
TESTGEN="$PWD/dist/testgen-baseline"
"$TESTGEN" --dry-run --package core_test \
  --test "Dry run preserves existing target bytes" \
  --comment 'Given: an existing valid Go test file containing a known test.
When: Engine.Generate is called with DryRun enabled for a distinct scenario.
Then: the returned source contains the new scaffold and the existing file bytes remain unchanged.' \
  internal/core/core_test.go
```

Inspect preview output, then run the same command **without `--dry-run`** to actually generate the scaffold. Do not claim dry-run wrote anything. Generate multiple scenarios sequentially, not with concurrent writers to the same file. Successful generation is exit code 0; errors are nonzero and must be investigated without bypassing safeguards. If a duplicate error occurs, examine the existing scenario and decide whether to reuse it or raise an actual contract difference; do not rename a duplicate merely to bypass detection.

Inspect `git diff -- <actual test path>` and the affected file. Confirm correct package/imports, exact identifier, original behavior description, existing tests preserved, and an intentionally failing function. Formatting-only changes may occur. The expected new body is:

```go
func TestDryRunPreservesExistingTargetBytes(t *testing.T) {
    // TODO: Implement test.
    t.Fatal("test not implemented")
}
```

The generated function is unfinished, not a completed behavioral test. Do not implement its assertions in this role. If running it is requested, use a focused Go test with the actual identifier and package and confirm it really runs and fails with the placeholder. This is scaffold execution evidence, **not RED**.

## 4. Handoff and stop

Use [the task handoff template](../../handoffs/TEMPLATE.md). Record the baseline revision/path/version, commands and exit statuses, target paths and exact identifiers, approved behavior, scaffold diff, remaining questions and expected next action. Give it to the independent test engineer. Stop the production implementation for that task until real tests and applicable RED evidence are returned. The test engineer replaces the placeholder with actual assertions and runs the test on the pre-feature code. After RED, the senior implements production behavior and verifies GREEN; the reviewer checks the final candidate independently.

When testing TestGen's own CLI or adapters, the real repository test may generate a deliberately failing **fixture** in `t.TempDir`, invoke Go on it and assert the failure reason. That is a product E2E assertion, not recursive scaffolding or an excuse to leave unimplemented repository tests. The final candidate E2E checks build and execute the candidate rather than relying solely on the older baseline generator.

No new language adapter, assertion, CLI flag, runtime dependency, Git operation or external action is authorized simply by using this skill. Follow [AGENTS.md](../../../AGENTS.md) and the assigned role's profile. Never claim a tool execution, check or handoff that did not occur.
