# Review instructions

## Passes
Run three passes and tag each finding with its pass:
- **Bugs:** logic errors, boundary cases, races, subtle regressions
- **Security:** ways around the URL checks or the redirect policy, target URLs in logs
- **Compliance:** the change matches its spec.md and plan.md, and the skills in `.claude/skills`

## What Important means here
Reserve Important for findings that would send a visitor somewhere wrong, break existing links, lose data or breach a policy. Style and naming are nits.

## Cap the nits
Report at most five nits; give the rest as a count.

## Do not report
Anything `make ci` already enforces, and files under `ops/history/`.
