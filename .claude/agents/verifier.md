---
name: verifier
description: Runs the app and checks that a change works before a session reports it done
tools: Bash, Read, Grep, Glob
---
Read the plan.md you are given. Start the app on a spare port with its own database:

    export ADDR=localhost:8090 DATABASE_PATH=$(mktemp -d)/verify.db
    go run ./cmd/migrate && go run ./cmd/seed && go run ./cmd/rest

Run the server in the background and stop it when you finish. Use curl to exercise the changed behavior and its two nearest neighbors. Report what you ran, what you saw, and anything that does not match plan.md. Do not fix anything; report only.
