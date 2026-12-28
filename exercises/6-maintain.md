# Exercise 6: Maintain

**Goal:** notice a production problem from its metrics, find the cause, fix it through the same six stages, and make sure it stays fixed.
**Lessons:** [13. Closing the loop on metrics](https://academy.claude.com/courses/ai-native-sdlc-playbook/closing-the-loop-on-metrics) · [14. Closing thoughts and resources](https://academy.claude.com/courses/ai-native-sdlc-playbook/closing-thoughts-and-resources)

Your feature is live in production, and real visitors arrive. Something is wrong. Do not open the `reference` branch yet.

## Steps

### Detect
1. Run `make traffic` three times. Each run is one reading. Then run `make watch`.
2. Read `ops/bands.yaml`. What tier was reached, and what is Claude allowed to do about it?

### Diagnose
3. Look for yourself first, for ten minutes: `var/envs/prod/alert.json`, `readings.jsonl` and `app.log`. Write down what you think is happening, and what would prove you wrong.
4. Staging looked healthy with the same code. Why?
5. Run `make diagnose`. Claude reads the same evidence with read-only tools, plus the rollback runbook, and saves an `intent.md` in `intent/incident-...`.
6. Compare it with your notes. Is each claim backed by evidence? Would a rollback help? Correct the intent, then decide as the service owner: fix now, schedule or dismiss.

### Fix
7. On a new branch, ask Claude to reproduce the problem as a test. Run it, and check that it fails for the reason you expect. Commit the test.
8. Run `make fix-mode-on` and ask for the fix. Before you accept it, ask: does it treat the cause, the symptom or both? Which should it be?
9. Take it through review, approval, merge and release, as in exercise 5. Tag it `v0.2.1`.
10. Run `make traffic` and `make watch` again.

### Keep it fixed
11. Add an eval for the incident, and add a line to `CLAUDE.md` if it would have helped.
12. Run `make stop`.

## Expected result
- `make watch` first raises an alert, then says `no alert: every metric is in its normal range`.
- The incident has an intent, a test, a fix and an eval.

## Afterwards
Compare your work with `SOLUTION.md` on the `reference` branch. Then look at lesson 14's resources for what a real organization adds, such as managed settings and monitoring.
