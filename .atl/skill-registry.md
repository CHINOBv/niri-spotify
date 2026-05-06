# Skill Registry

**Delegator use only.** Any agent that launches sub-agents reads this registry to resolve compact rules, then injects them directly into sub-agent prompts. Sub-agents do NOT read this registry or individual SKILL.md files.

See `_shared/skill-resolver.md` for the full resolution protocol.

## User Skills

| Trigger | Skill | Path |
|---------|-------|------|
| implementing a change, preparing commits, splitting PRs, or planning chained or stacked PRs | work-unit-commits | /home/david/.config/opencode/skills/work-unit-commits/SKILL.md |
| drafting or posting feedback, review comments, maintainer replies, Slack messages, or GitHub comments | comment-writer | /home/david/.config/opencode/skills/comment-writer/SKILL.md |
| writing guides, READMEs, RFCs, onboarding docs, architecture docs, or review-facing documentation | cognitive-doc-design | /home/david/.config/opencode/skills/cognitive-doc-design/SKILL.md |
| PR would exceed 400 changed lines, planning chained PRs, stacked PRs, or reviewable slices | gentle-ai-chained-pr | /home/david/.config/opencode/skills/chained-pr/SKILL.md |
| creating a GitHub issue, reporting a bug, or requesting a feature | issue-creation | /home/david/.config/opencode/skills/issue-creation/SKILL.md |
| creating a pull request, opening a PR, or preparing changes for review | branch-pr | /home/david/.config/opencode/skills/branch-pr/SKILL.md |
| writing Go tests, using teatest, or adding test coverage | go-testing | /home/david/.config/opencode/skills/go-testing/SKILL.md |
| user says "judgment day", "judgment-day", "review adversarial", "dual review", "doble review", "juzgar", "que lo juzguen" | judgment-day | /home/david/.config/opencode/skills/judgment-day/SKILL.md |
| creating a new skill, adding agent instructions, or documenting patterns for AI | skill-creator | /home/david/.config/opencode/skills/skill-creator/SKILL.md |

## Compact Rules

Pre-digested rules per skill. Delegators copy matching blocks into sub-agent prompts as `## Project Standards (auto-resolved)`.

### work-unit-commits
- Commit by deliverable work unit, never by file type (no separate "models"/"services"/"tests" commits)
- Keep tests in the same commit as the behavior they verify
- Keep docs with the user-visible change they explain
- Each commit must have one clear purpose and tell a story a reviewer can follow
- Conventional commit format: `type(scope): description`
- Each commit is a candidate chained PR — rollback must be reasonable without reverting unrelated work

### comment-writer
- Start with the actionable point — don't recap the whole PR first
- Be warm and direct, like a thoughtful teammate, not a corporate bot
- 1-3 short paragraphs or a tight bullet list
- Explain WHY when asking for a change (technical reason)
- Match the thread language — Spanish: use Rioplatense (voseo: podés, tenés, fijate, dale)
- No em dashes — use commas, periods, or parentheses

### cognitive-doc-design
- Lead with the answer/decision/action first, context comes after
- Progressive disclosure: happy path first, then details, then edge cases
- Chunk related info into small sections; keep flat lists short
- Prefer tables, checklists, and templates over dense prose
- Use signposting (headings, labels, callouts) so readers know where they are
- PR docs: state what to review first, what's out of scope, link previous/next PR

### gentle-ai-chained-pr
- MUST split when a PR exceeds 400 changed lines (additions+deletions) unless `size:exception`
- Design each PR for ≤60-minute human review
- Every chained PR must: state where it starts, ends, what came before, what comes next
- Every chained PR must be autonomous — CI green, clear rollback, verifiable alone
- Include dependency diagram in every child PR, mark current PR with 📍
- For chains >2 PRs: create draft tracker PR listing all children + statuses
- Honor SDD `delivery_strategy`: ask, auto-chain, or require/record `size:exception`

### issue-creation
- Blank issues disabled — MUST use template (bug_report.yml or feature_request.yml)
- Every issue auto-gets `status:needs-review` label
- Maintainer MUST add `status:approved` before any PR can be opened
- Questions go to Discussions, not issues
- Search existing issues for duplicates before creating
- Bug report requires: pre-flight checks, description, steps to reproduce, expected/actual behavior, OS, agent/client, shell

### branch-pr
- Every PR MUST link an approved issue (Closes/Fixes/Resolves #N) — no exceptions
- Every PR MUST have exactly one `type:*` label
- Branch naming: `^(feat|fix|chore|docs|style|refactor|perf|test|build|ci|revert)/[a-z0-9._-]+$`
- Conventional commits required: `type(scope): description`
- Never add "Co-Authored-By" or AI attribution to commits
- Run shellcheck on modified shell scripts before pushing
- PR body must include: linked issue, PR type, summary, changes table, test plan, contributor checklist

### go-testing
- Use table-driven tests for pure functions: struct with name/input/expected/wantErr + t.Run
- Test Bubbletea TUI: call m.Update(tea.KeyMsg{...}) directly, check state transitions
- For full TUI flows: use teatest.NewTestModel(t, m) with tm.Send() and tm.WaitFinished()
- Golden file testing: save expected output to testdata/, compare with -update flag support
- Mock dependencies with interfaces, use t.TempDir() for file operations
- Integration tests use t.Skip with -short flag

### judgment-day
- Launch TWO independent judges via delegate (async, parallel) — never sequential, never review yourself
- Both judges get identical prompts + identical Project Standards block + same target
- Synthesize: Confirmed (both found) = fix; Suspect (one found) = triage; Contradiction = escalate
- WARNING classification: "real" (normal user can trigger) vs "theoretical" (contrived scenario)
- After fixes: re-launch BOTH judges. After 2 iterations, ASK user before continuing
- APPROVED = 0 confirmed CRITICALs + 0 confirmed real WARNINGs. Theoretical warnings and suggestions may remain.
- Never push/commit/summarize until every JD reaches terminal state (APPROVED or ESCALATED)

### skill-creator
- Skills are at `skills/{skill-name}/SKILL.md` with optional assets/ and references/ dirs
- Frontmatter: name, description (with Trigger: keyword), license Apache-2.0, metadata.author gentleman-programming
- Start with critical patterns, use tables for decision trees, keep code minimal
- Naming: `{technology}` for generic, `{project}-{component}` for project-specific
- references/ points to LOCAL files only, not URLs
- Don't create skills for trivial/one-off patterns or when docs already exist

## Project Conventions

No convention files found in project root. Project directory is empty.
