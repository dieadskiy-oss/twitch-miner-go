# VPS deployment and transfer

This fork is portable Go software. Replit is a development environment only;
neither PostgreSQL nor any Replit service is required for file-based operation.
The optional existing PostgreSQL mode stays external and is not migrated.

## Prepare once

Requirements: Linux, Git, Docker with Compose v2 and Buildx; or Go 1.25.7+ for a
native build. With Ubuntu's distro packages, install `docker-buildx` explicitly:
it is not necessarily installed together with `docker.io` and `docker-compose-v2`.

```sh
git clone https://github.com/dieadskiy-oss/twitch-miner-go.git
cd twitch-miner-go
cp config.yaml.example config.yaml
cp .env.example .env
chmod 600 .env config.yaml
```

Replace `your_twitch_username` in `config.yaml`. Add more entries under `accounts`
for multiple accounts. The sample follows followed channels with two watch slots.
It is a template, not a preconfigured working Twitch account.

Keep all secrets in `.env`, never in YAML:
`TWITCH_AUTH_TOKEN_<UPPERCASE_USERNAME>`, `TWITCH_PASSWORD_<UPPERCASE_USERNAME>`,
`TELEGRAM_TOKEN_<UPPERCASE_USERNAME>`, `TELEGRAM_CHAT_ID_<UPPERCASE_USERNAME>`,
`DISCORD_WEBHOOK_<UPPERCASE_USERNAME>`, and other existing notification variables.
Global values without the account suffix are fallbacks. An authenticated proxy
belongs in `PROXY_<UPPERCASE_USERNAME>`, not YAML.

Existing YAML or PostgreSQL JSON containing inline credentials is rejected.
Move the values yourself into `.env` and remove their old copies. The application
does not delete, redact, or rewrite old credential-bearing records automatically.
Cookie files under `data/cookies` are runtime session state, not configuration;
they must be protected and never committed.

## Native development, including Replit

From this directory, after the one-time setup above:

```sh
go run ./cmd/twitch-miner-go -no-tray -no-banner
```

Or build once, then run `./twitch-miner-go`:

```sh
go build -o twitch-miner-go ./cmd/twitch-miner-go
./twitch-miner-go -no-tray -no-banner
```

The application loads `.env` from its working directory. Use an authorized test
account. If no valid cached session or environment token exists, the existing
device-code login flow requests authorization. Never paste credentials into chat.
Runtime client identifiers may require updates if Twitch changes its clients.

## Docker Compose

```sh
docker compose up -d
docker compose logs -f
curl -i http://127.0.0.1:8080/healthz
```

Compose builds this fork locally, uses a multi-stage distroless runtime, mounts
`./data` at `/data`, and restarts unless stopped. The HTTP port is loopback-only:
use an SSH tunnel rather than exposing an unprotected dashboard.
`/healthz` and `/health` have the same response. No running miners means HTTP 503,
not a claim that Twitch authorization succeeded. Docker marks the container
unhealthy but does not automatically restart it solely because of that status.

The config file must already exist; Compose will not create a directory in its
place. It is mounted read-only. The localhost-only config editor is for native
operation, not exposed by Compose. Edit the host config in place; if your editor
replaces it atomically, recreate the container to refresh the file bind mount:

```sh
docker compose up -d --force-recreate
```

The default image name is `twitch-miner-go:local`; changing `TWITCH_MINER_IMAGE`
alone changes the tag of the local build, not the source. To explicitly use an
already published image, also set `TWITCH_MINER_PULL_POLICY=always`. No upstream
image is pulled by default.
For first-time device-code login, use `docker compose logs -f` to see the prompt.
After successful authorization the cookie file persists in `./data/cookies`.

## Transfer from Replit or another Linux machine

1. Build/check the same fork revision on the destination.
2. Stop the source miner to take a consistent copy; do not run two instances
   against the same account during transfer.
3. Transfer `config.yaml`, `.env`, and `data/` over an encrypted connection,
   for example `scp`/`rsync` over SSH. These are sensitive files; do not upload
   them to GitHub or attach them to chat.
4. If the source uses `DATA_DIR`, copy its contents, not its parent directory.
   For older versions, also copy `cookies/` and `streaks/` into the destination
   `data/cookies/` and `data/streaks/`. Keep the old copies until verified.
5. Preserve the same `COOKIE_ENCRYPTION_KEY` in `.env` if cookies are encrypted.
   Copying encrypted cookies without the key will not retain the login.
6. Set `.env` `DATA_DIR=./data` for a native checkout, or an absolute path for a
   service. Compose overrides it to `/data` inside the container.
7. Run `docker compose up -d` and check health and logs. Confirm authorization
   was reused, rather than assuming that an existing file is still a valid token.

Native startup also copies missing legacy `cookies/*.json` and `streaks/*.json`
from the current working directory into `DATA_DIR`. It never overwrites a
destination or removes the source. Keep the working directory explicit.

## Ubuntu/Debian without Docker

Build with Go installed, create `config.yaml`, then run the existing interactive
installer through the portable entry point:

```sh
go build -o twitch-miner-go ./cmd/twitch-miner-go
sudo bash install.sh
```

The wrapper reuses `tools/install-service.sh` (systemd/OpenRC), not a second
installer. It asks before enabling or starting the service. Select a dedicated
existing non-root service user. The installer does not provision system accounts.
Select an absolute config file path and data path, normally
`/etc/twitch-miner-go/config.yaml` and `/var/lib/twitch-miner-go`.
Populate the separate environment file shown by the installer before starting.
Do not put relative `DATA_DIR` overrides in a service environment file.
For native operation the existing HTTP server may bind all interfaces; use a
firewall or configured dashboard authentication before enabling the service.

Copy session files into `/var/lib/twitch-miner-go/cookies/` before starting if
you want to reuse a previous login. Keep the files owned by the service user.
The unit supplies `DATA_DIR`, runs with an explicit working directory, sends
SIGTERM on stop, and gives the process 40 seconds; the existing application
shutdown timeout is 30 seconds.

```sh
sudo systemctl status twitch-miner-go
sudo journalctl -u twitch-miner-go -f
sudo systemctl stop twitch-miner-go
```

`sync` in the old installer still targets legacy directory installations.
For single-file mode, update the selected config file directly. The hardened
systemd unit mounts configuration read-only; use a host editor, not web writes.

## Configuration, logs, and compatibility

- Priority: explicit `-config` > `CONFIG_PATH` > existing `config.yaml` > `configs/`.
- File mode validates the full account list before any changes. An invalid
  update keeps the last valid set; `accounts: []` deliberately stops all miners.
- Legacy `configs/<username>.yaml` continues to load with its previous behavior.
- Default local state is `./data`; use an absolute `DATA_DIR` for services.
- Console logs go to Docker/journald. Set `LOG_DIR=true` for additional application
  files under `DATA_DIR/logs`. Explicit legacy `LOG_DIR`/`-log-dir` paths remain
  supported; choose a location inside `DATA_DIR` for a self-contained transfer.
- File logs have no automatic rotation in this version. Use Docker/journald
  retention or external log rotation; monitor free disk space.
- `.env.example` disables optional upstream telemetry. Do not remove that setting
  unless you intend to enable the existing heartbeat behavior.
- PostgreSQL, when enabled, remains external; back it up separately.

## Verification still required before unattended operation

Unit tests/builds do not prove live Twitch login, 24-hour stability, reconnection
after a real network outage, or operation on a clean VPS. Complete those checks
with an authorized test account on the target host before calling the migration
accepted. No such deployment or live authorization is performed by this guide.
