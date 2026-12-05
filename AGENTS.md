# Agent instructions

TestGen creates deterministic, deliberately failing test scaffolds, not test implementations or production code. Keep CLI parsing, orchestration, adapters, and filesystem operations separate. Adapters return source and never write files; register them explicitly. Preserve source, reject unsafe targets, and verify generation before replacing files. Changes must not modify unrelated files.

Use test-driven development: write and run a failing behavioral test, implement the smallest change, run the test and full suite. Never claim verification without execution or silently disable tests. Run `go fmt ./...`, `go vet ./...`, `go test -count=1 ./...`, and `go test -race -count=1 ./...` where supported. Document user-facing changes and adapter conventions; add meaningful tests and update contribution guidance for new languages.

Use the standard library unless a dependency is justified. Do not add AI or LLM dependencies, unsupported language placeholders, unnecessary infrastructure, or speculative adapter abstractions. Do not implement assertions in generated scaffolds or generate application code. Keep code clear, portable, and reviewable. Done means requirements, tests, documentation and safety have been checked; identify anything unverified.
