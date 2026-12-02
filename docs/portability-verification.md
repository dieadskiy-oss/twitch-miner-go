# Portability implementation verification

Date: 2026-12-02. Scope: approved Stage 2 portability design. This is not a
live-account or clean-VPS acceptance report.

## Implemented

- Single `config.yaml` document with an `accounts` list, account-name validation,
  duplicate detection, environment overrides, and legacy directory fallback.
- Whole-document validation before file-mode account changes. Invalid updates
  preserve running miners; an explicit empty list stops all accounts.
- Existing local web/TUI editor adapted to the document format, including
  account creation, reading, updating, and deletion.
- Inline authentication/notification secrets rejected in YAML/JSON. Secret
  values are excluded from configuration serialization; authenticated proxies
  are configured through the environment and excluded from JSON/YAML output.
- Missing legacy cookies and streak files copied into `DATA_DIR` without
  replacing destination files or removing sources.
- `/healthz` added as an unauthenticated alias of `/health`; dashboard
  authentication remains in force for other endpoints.
- Local Docker Compose build, persistent host data directory, loopback HTTP
  publication, restart policy, and shutdown grace period.
- Existing systemd/OpenRC installer adapted, with `install.sh` as its entry
  point. No service was installed or started.
- Russian operator instructions in README, original upstream reference retained,
  and separate `DEPLOY.md` transfer guide.
- Audit correction: an existing systemd/OpenRC installer was missed in the
  initial audit. `AUDIT.md` now names it and distinguishes code inspection from
  a real service installation.

## Executed checks

| Check | Result |
| --- | --- |
| Local toolchain | Go 1.26.11 on Linux; module minimum remains Go 1.25.7 |
| `go test ./...` | Passed |
| `go vet ./...` | Passed |
| `go build ./...` and native command build | Passed |
| Race detector: config, editor, data directory, file watcher, server | Passed |
| Regression tests for legacy inline secrets, output redaction, and refusing to overwrite a secret-bearing legacy file | Passed |
| Native smoke run with isolated `accounts: []` | Started successfully without live account credentials |
| `/healthz` in idle mode | Returned expected HTTP 503 and zero miners |
| Native editor list API | Returned HTTP 200 |
| SIGTERM smoke check | Process exited successfully and reported shutdown complete |
| Compose schema/interpolation validation | Passed using isolated copies of `.env.example` and `config.yaml.example` |
| `bash -n install.sh tools/install-service.sh` | Passed |

An initial Compose validation in the source checkout reported a missing `.env`.
`--env-file` supplies interpolation values but did not satisfy the service's
required `env_file` path in that invocation. Validation was completed in an
isolated fixture containing only the public example files; no real secrets were
read, created, or submitted for testing.

## Not executed and remaining limitations

- No real Twitch authorization, token reuse against Twitch, reward mining,
  network-disconnect recovery test, or 24-hour run.
- No Docker image build/runtime test or clean VPS transfer. Compose validation
  is not proof that the image boots on a destination host.
- No real systemd/OpenRC installation or service restart.
- `golangci-lint` and `graphify` are unavailable in this workspace; they were not
  installed or claimed as passed.
- Docker and hardened systemd configurations keep the config read-only; use a
  host editor there. Native localhost editor mode supports writes.
- A Docker single-file bind mount must be refreshed by container recreation if
  a host editor replaces its inode instead of updating the file in place.
- Application file logs have no internal rotation. Use journald/Docker retention
  or host log rotation. Existing explicit log-directory overrides remain valid.
- Optional PostgreSQL is external and must be backed up separately.
- Memory use on a 512 MB–1 GB VPS has not been measured.
- Existing public upstream documentation remains below the Russian README
  instructions; fork-specific instructions and `DEPLOY.md` take precedence.
- No Stage 3 features, automatic upstream updates, or deployment were performed.
