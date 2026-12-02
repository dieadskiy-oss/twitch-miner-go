# Portability implementation verification

Date: 2026-12-02. Scope: approved Stage 2 portability design, an isolated idle
Docker smoke test on Ubuntu VPS, and a separately authorized Twitch login and
saved-session reuse test. Full mining, migration, and 24-hour acceptance remain
incomplete.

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

## Isolated Twitch authentication and saved-session reuse

The operator authorized a test-account login and confirmed it on Twitch's
official activation page. A temporary test-only Go overlay instantiated the
existing authenticator without starting the miner application. The probe was
compiled locally and run inside the previously built runtime image; no permanent
auth-only product command or production-code change was introduced.

The probe allowed HTTP requests only to Twitch's device-code, token, and token
validation endpoints. It did not start miners, predictions, chat clients,
notifications, dashboards, or telemetry. Authenticator logs and console output
were suppressed; private status files contained only allowlisted status fields.
No OAuth token or cookie value was inspected or copied into this report.

| Check | Result |
| --- | --- |
| First login | Twitch device-code authorization completed; token validation returned HTTP 200 and the configured account identity matched |
| Session persistence | Existing authenticator saved the cookie file in a private mounted data directory; metadata confirmed a nonempty file with mode 0600 |
| New-container reuse | A second, newly created container used the same data mount with `SetSkipUnauth(true)`; authentication succeeded without another activation code |
| New-container validation | Twitch validation returned HTTP 200; the probe reported `authenticated`, `cookie_saved: true`, and `reuse_only: true` |
| Process isolation | Neither auth probe published any host ports; root filesystem was read-only, capabilities dropped, and no miner entrypoint was executed |
| Final state | Both auth probes exited with code 0 and no OOM kill; the original idle test container was also stopped; zero running containers remained |

Generated session credentials remain only in the private VPS test data directory.
This test confirms the existing authentication module and saved-session reuse,
not a configured full-miner startup or transfer of an existing Replit session.

## Ten-minute watch-only live test

The operator separately requested a ten-minute viewing and point-balance test
of `BadgeTracker`. The channel was confirmed live and the read-only channel
points context returned an initial balance before the timed test. The
`LoadChannelPointsContext` method was deliberately not called because it can
claim an available bonus. Instead, an isolated probe read the balance directly
and called the existing minute-watched/HLS segment submission method for that
single channel.

| Check | Result |
| --- | --- |
| Target stream | `BadgeTracker` was live |
| Initial balance | 4,950 points |
| Duration | 600 seconds |
| Successful watch events | 29 |
| Watch submission errors | 0 |
| Final balance | 4,970 points |
| Observed change | +20 points during the test |
| Other application actions | No predictions, raids, drops, bonus claims, chat, notifications, or full miner services |
| Probe container | Isolated from host ports, read-only root filesystem, 128 MiB memory and 0.5 CPU limits; exited 0 without OOM |
| Final state | Probe exited; zero running Docker containers remain |

This is a positive live test of the watch request path and observed account
balance increase for one ten-minute window. It does not prove that every point
increase was caused solely by these 29 requests; Twitch's independent reward
timing can vary. It does not establish sustained reconnect behavior, multiple
channel fairness, restart behavior of the full miner, or 24-hour stability.

## PubSub recovery after an isolated network outage

The operator separately authorized a live reconnection test. A temporary probe
used the existing PubSub connection pool with exactly one acknowledged
authenticated-user community-points topic and a no-op message handler. It did
not start the full miner, channel point claims, chat, drops, predictions, or
notifications.

The probe was the only container on a temporary dedicated Docker bridge. It had
no host port mappings, a read-only root filesystem, the saved cookie directory
mounted read-only, dropped Linux capabilities, and CPU/memory/PID limits. Only
that container was disconnected from the bridge; no host firewall rule or
VPS-wide network interface was changed.

| Check | Result |
| --- | --- |
| Initial connection | Twitch accepted one authenticated user-points topic |
| Injected outage | The probe container remained off its dedicated bridge until the existing heartbeat/dead-socket timer detected the broken connection; that product threshold is governed by a four-minute ping interval and five minutes without a PONG |
| Pool behavior | The existing PubSub pool created one replacement connection automatically |
| Topic recovery | The replacement connection sent and received the topic subscription acknowledgement; the probe found no subscription rejection |
| Reconnection after network restoration | 3 seconds from restoring the bridge until the new socket and topic were confirmed ready |
| Probe result | `reconnected`, topic restored, one connection; process exit 0 with no OOM kill |
| Cleanup | The temporary test container and dedicated bridge were removed; zero containers are running |

The time waiting to detect the outage was approximately eight minutes because
the existing implementation checks for a dead PubSub connection on its
four-minute heartbeat timer. The three-second recovery measurement starts after
the network was restored; it is not the total outage detection time.

## Not executed and remaining limitations

- Predictions and drop claims remain untested.
- IRC chat-server reconnection, repeated/flapping outages, and 24-hour stability
  remain untested. PubSub recovery was tested once with one topic.
- No migration of an existing authenticated installation from Replit to the VPS,
  and no full-miner restart test using the saved session. Session reuse above
  was verified with an authentication-only probe in a new container.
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
  deployment were performed. All isolated test containers are stopped.
