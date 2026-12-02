# Portability implementation verification

Date: 2026-12-02. Scope: approved Stage 2 portability design, including an
isolated idle Docker smoke test on Ubuntu VPS. This is not a live-account,
session-transfer, or 24-hour acceptance report.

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
  point. No miner systemd/OpenRC service was installed or started.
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

## Ubuntu VPS Docker smoke test

The operator separately authorized Docker installation and a brief container
test without a Twitch account. The SSH host fingerprint was confirmed by the
operator before password authentication. Server access credentials were not
placed in the miner configuration, source tree, image, or this report.

| Check | Result |
| --- | --- |
| Target | Ubuntu 24.04 LTS, x86_64, one vCPU, approximately 1.9 GiB RAM |
| Runtime tooling | Ubuntu packages: Docker 29.1.3, Compose 2.40.3, Buildx 0.30.1 |
| Source | Public fork archive pinned to `eee96946a0789ef7df301679681325809bfd6e7e`, in a new isolated directory |
| Configuration | `accounts: []`; telemetry disabled; no Twitch credentials |
| Build and start | `docker compose --progress plain -p twitch-miner-smoke-eee9694 up -d` built the Dockerfile and started the service successfully |
| Container compiler | Dockerfile's Go 1.25.7 Alpine builder completed the static build |
| Runtime | Distroless final image started successfully |
| HTTP | `/healthz` and `/health` returned the expected HTTP 503 with zero miners |
| Port publication | Container port 8080 was published only to host `127.0.0.1:8080` |
| Persistent mount | A clearly labelled, non-secret host test marker was readable at `/data` inside the container via `docker cp`, and matched byte-for-byte |
| Idle resource sample | Approximately 2.1 MiB container memory and 0.00% CPU in one idle sample; not a mining workload measurement |
| Graceful stop | Compose stop delivered SIGTERM; logs reported shutdown complete; exit code 0, no OOM kill, zero restarts |
| Final state | Test container stopped; source, image, build cache, and test artifacts retained for later inspection |

The marker test verifies the data mount, not retention of a Twitch login.
It did not exercise a container restart/recreation with saved account cookies.
An idle HTTP 503 is an intentional readiness result, not successful Twitch
authentication. No account miners or channel-point collection were started.

## Not executed and remaining limitations

- No real Twitch authorization, token reuse against Twitch, reward mining,
  network-disconnect recovery test, or 24-hour run.
- No migration of an existing authenticated installation to the VPS, and no
  verification that a Twitch session survives container restart or recreation.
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
- Mining memory use on a 512 MB–1 GB VPS has not been measured. The idle sample
  above was taken on a larger VPS and cannot establish that requirement.
- Existing public upstream documentation remains below the Russian README
  instructions; fork-specific instructions and `DEPLOY.md` take precedence.
- No Stage 3 features, automatic upstream updates, or permanent live-account
  deployment were performed. The isolated idle test container is stopped.
