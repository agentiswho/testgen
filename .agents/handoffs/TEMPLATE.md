# Task handoff — <task-id>

> Copy into a task-specific local record or transfer these fields through the harness. Keep timestamps in UTC (ISO 8601). Update the same record as ownership changes. Preserve prior evidence; do not include credentials, private logs or unsupported claims. `NOT_RUN` must include a reason. The PR should carry durable, relevant evidence.

## Task contract

- Task / issue link:
- Current owner / next owner:
- Status: `PLANNED` / `SCAFFOLDED` / `RED_VERIFIED` / `GREEN_VERIFIED` / `IN_REVIEW` / `CHANGES_REQUESTED` / `APPROVED` / `DONE` / `BLOCKED`
- Task start (UTC):
- Task end (UTC, when actually complete):
- Estimated duration (optional, if genuinely agreed):
- Actual elapsed (calculate after completion; distinguish elapsed time from active execution):
- Base branch and exact commit:
- Current branch / candidate commit or diff identity (if not committed):
- Approved requirements and acceptance criteria:
- In scope / out of scope:
- Decisions, assumptions, open questions / blockers:
- Baseline verification: commands, exit codes, observed failures (if any):

## Senior -> Test engineer

- TestGen baseline revision / version / resolved executable (or `NOT_APPLICABLE` with reason):
- Scenario list and scaffold diff (add one row per scenario; use exact identifiers):

| Acceptance criterion | Path | Test identifier | Given / When / Then and protected state | Generation/inspection evidence |
| --- | --- | --- | --- | --- |
| | | | | |

- Actual generation command(s), exit statuses and output (redacted):
- Existing tests reused / why no new scaffold was required:
- Scaffold execution result, if performed (not behavioral RED):
- API constraints or missing declarations:
- Test engineer's assignment and stop condition:
- Handoff timestamp:

## Test engineer -> Senior

- Exact base revision plus test diff / candidate identity:
- Files and identifiers implemented:
- Assertions and observable behavior covered:

| Test identifier | Focused command | Exit code | Discovered? | Result (`RED_VERIFIED`, `ALREADY_PASSES`, `BLOCKED`, `NOT_RUN`) | Observed reason |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

- Evidence that failures are behavioral, not placeholders/compile failures/unrelated failures:
- Unexpected baseline failures, uncertainties and proposed missing scenarios:
- Any approved contract change / reason and authority:
- Next action / handoff timestamp:

## Senior -> Code reviewer

- PR link and exact base/head SHA (or exact local diff if not yet pushed):
- Implementation summary, acceptance criteria mapping and affected files:
- RED evidence reference or documented reason RED is not applicable:
- GREEN focused results (commands, exit codes, actual output summary):
- Full suite / race / vet / formatting / build / E2E results and limitations:
- CI workflow links and status for this head:
- Documentation / changelog / compatibility changes:
- Remaining risk, blockers and next action / handoff timestamp:

## Code reviewer -> Senior

- Reviewed base/head SHA or diff identity:
- Scope and verification independently performed (commands, exit codes, limitations):
- CI status and exact head checked:

| Severity | Blocking? | File:line / issue link | Trigger and impact | Evidence | Recommended correction |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

- Verdict: `APPROVE` / `REQUEST_CHANGES` / `COMMENT` / `BLOCKED`
- GitHub review/comment link if submitted, or reason it was not submitted:
- Open findings or required re-review:
- Next owner and handoff timestamp:

## Integration / release (senior only)

- Final reviewed commit and required CI conclusion:
- Commit(s), PR, merge result or other assigned delivery target:
- Release authorization, version, exact tag/commit (only if assigned):
- Release workflow / published URL, checked assets and checksum evidence:
- Unverified checks, unresolved blockers or follow-ups:
- Final task status and completion timestamp:

## History (append one entry per transition)

| UTC timestamp | From -> To | Status | Revision | Evidence / next action |
| --- | --- | --- | --- | --- |
| | | | | |
