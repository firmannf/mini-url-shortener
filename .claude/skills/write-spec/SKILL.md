---
name: write-spec
description: Turn an accepted intent.md into spec.md. Use when asked for a spec, requirements or a design for an intent.
argument-hint: intent/<name>
---
# Write a spec

Read the intent in the folder given in the arguments, and the current code. Load the `api-conventions` and `redirect-policy` skills and apply them.

Write `spec.md` beside the intent with these sections:

1. **Header:** the intent it comes from, its status, and the skills applied.
2. **Requirements:** numbered R1, R2 and so on. Each one can be tested.
3. **Design:** changes to the API, data and code. Name the protected files it touches.
4. **How each constraint is met:** a table.
5. **Open questions from the intent:** answered, or carried forward as a concern.
6. **Areas of concern:** numbered, each with an owner. Always flag where the intent and a skill, or two skills, contradict each other. Propose an answer but do not decide it.

Do not write code.
