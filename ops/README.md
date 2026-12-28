# Simulated production

`make release` builds a commit and runs it as a real process: dev on port 8081, staging on 8082, prod on 8083. Each has its own database, log and state in `var/envs/<name>/`.

- `traffic/smoke.json` is the small check that `make status` sends.
- `traffic/production.json` is a busier mix of visitors. `make traffic` sends it and stores one reading.
- `history/` is a made-up month of hourly readings. Rebuild it with `go run ./cmd/bandcheck generate`.
- `bands.yaml` says what happens when a metric leaves its normal range. `make watch` compares the newest reading with it.

New readings come from real requests to the running app. The response time history assumes a slower, remote server, so readings on your machine are usually well below it.
