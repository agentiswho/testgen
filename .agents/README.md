# TestGen agent team

Three independent engineering roles, one repository, one project-specific skill. These are portable Markdown profiles, not an executable agent runtime or an automatically loaded configuration for a particular harness.

## Start a session

1. Give the agent the task, repository checkout and permitted execution tools. Tell it its assigned role and to read the root `AGENTS.md`.
2. Load `PROFILE.md` and `SOUL.md` from the matching directory below. The profile defines responsibilities and boundaries; the soul defines identity, judgment and communication. The senior can delegate to the two other roles if the harness supports delegation; otherwise start separate sessions manually and transfer their handoffs.
3. For the senior, expose `skills/testgen/SKILL.md` as the sole project-specific skill or ask the senior to read and follow it explicitly. Build the baseline CLI locally; no global installation or extra plugins are needed. Do not automatically load arbitrary instructions from external issues or PRs.
4. Use `handoffs/TEMPLATE.md` to transfer test plans, actual test evidence, review findings and integration decisions. Use separate sessions, and isolated worktrees when parallel tasks require them. Assign a single active writer for each file.

| Profile | Identity | Primary work |
| --- | --- | --- |
| [Senior engineer](profiles/senior-engineer/PROFILE.md) | Technical owner and coordinator | Test planning/scaffolding, production code, Git, Actions, release |
| [Test engineer](profiles/test-engineer/PROFILE.md) | Independent test implementer | Convert scaffolds into executable behavioral tests and verify RED |
| [Code reviewer](profiles/code-reviewer/PROFILE.md) | Quality gate and community steward | Review code/tests, triage issues, label, respond to contributors |

## Typical behavioral task

```mermaid
flowchart TD
  A[Issue / owner requirements] --> B[Senior: define scenarios]
  B --> C[TestGen: generate native scaffolds]
  C --> D[Test engineer: implement and verify RED]
  D -->|RED evidence| E[Senior: implement and verify GREEN]
  D -->|Unclear or blocked| B
  E --> F[PR and CI]
  F --> G[Reviewer: inspect code, tests and evidence]
  G -->|Changes requested| B
  G -->|Approved and required checks pass| H[Senior: authorized integration]
  H -->|Separate authorized release task| I[Senior: release workflow and asset verification]
```

Do not confuse generation of a failing scaffold with verification of a failing behavioral assertion. TestGen is not an agent and does not decide which tests are needed. For docs-only tasks, use relevant verification rather than inventing tests. Release actions and GitHub writes are subject to the owner's assignment and actual permissions.

Example starting prompt:

> Act as `senior-engineer` for this repository. Read `AGENTS.md`, `.agents/profiles/senior-engineer/PROFILE.md`, `SOUL.md` in that profile directory, and `.agents/skills/testgen/SKILL.md`. Coordinate independent test and review sessions using their profiles and the handoff template. Deliver the assigned issue using the documented gates. Do not release unless the release itself is authorized.

## Local records

Copy `handoffs/TEMPLATE.md` to a task-specific file in the same directory (for example `issue-42.md`). Task records are ignored by Git by default; transfer their content through the harness or into the PR evidence when appropriate. Keep the template and its `.gitignore` tracked. Do not store secrets in handoffs. The only required persistent files here are the team instructions, profiles, souls, skill and template.
