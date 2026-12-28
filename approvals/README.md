# Human approvals

- `protected-paths.txt` lists the code a person must review. The edit hook and the release tools read it. GitHub reads the same paths from `.github/CODEOWNERS`, and `make policy` fails if the two differ.
- `code/` holds one record for each reviewed state of that code. The file name is a fingerprint of the contents, so changing any protected file ends the approval.
- `releases/` holds change tickets. Each one authorizes one version tag, at one commit, for production. Moving the tag ends the approval.

Create records with `make approve` and `make approve-release`, never by hand.

## Limits
This is a practice control on your own machine, not a security boundary. Claude runs as you, so a determined session could write these files. On GitHub, a second account run by the same person is not an independent review. The hooks block the obvious routes, and a real setup would keep approvals somewhere the agent cannot write, with hooks in managed settings.
