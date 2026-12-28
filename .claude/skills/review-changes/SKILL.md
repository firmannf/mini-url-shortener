---
name: review-changes
description: Review the current branch against REVIEW.md. Use when asked to review a branch, a diff or a pull request in this repo.
---
# Review changes

1. Read `REVIEW.md`, and the `intent.md`, `spec.md` and `plan.md` this change belongs to under `intent/`.
2. Read the diff with `git diff main...HEAD`, plus enough surrounding code to judge it.
3. Run the three passes in `REVIEW.md`. Check that each finding is real before you report it.
4. Reply with a table: severity, file and line, issue. Name the pass each finding came from, and cite the requirement for compliance findings.

Report only. Do not fix anything, approve anything or merge.
