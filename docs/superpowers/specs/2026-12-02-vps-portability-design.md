# VPS Portability Design

## Intent and Why

Prepare the existing Go miner for a predictable Replit-to-VPS move without making Replit a runtime dependency. The operator should be able to run it with one local command or Docker Compose, keep persistent files together, and retain existing credentials during the configuration transition.

The user selected a single root `config.yaml` containing an `accounts` list. Existing `configs/<username>.yaml` deployments must remain readable during the transition.

## Goals

- Load multiple accounts from one `config.yaml`, with environment variables overriding configuration values.
- Keep secrets in `.env`/process environment only; do not serialize secrets into config files or API-generated JSON.
- Store local runtime state and application file logs under `DATA_DIR`, defaulting to `./data`; preserve existing cookie files without deleting the originals.
- Make Compose build this fork by default, persist `/data`, and expose an unauthenticated health probe at `/healthz`.
- Keep `/health` as a compatibility alias.
- Reuse and adapt the existing `tools/install-service.sh` systemd/OpenRC installer rather than introducing a second installer.
- Preserve the embedded localhost-only config editor and adapt it to the single-file format.
- Add the requested VPS transfer guide at `DEPLOY.md` and a Russian operator README.
- Preserve optional PostgreSQL mode without migrating or replacing its database.

## Non-goals

- No new Stage 3 features such as Telegram controls, proxy-per-account, SQLite reward history, scheduled backups, or Prometheus metrics.
- No deployment to a VPS, no changes to a live Twitch account, and no request for Twitch credentials.
- No destructive conversion or deletion of existing `configs/`, cookie, streak, database, or log files.
- No replacement of PostgreSQL or adoption of Replit services.

## Constraints and Assumptions

- Go and the current dependency set remain in use; add no dependency unless implementation proves it necessary.
- The existing optional PostgreSQL database remains external and is still selected with `DB_ENABLED`/`DB_DSN`. `DATA_DIR` covers local files, not a remote PostgreSQL server. This preserves data and the current database mode.
- If `config.yaml` exists, it is authoritative. If it is absent, the existing directory-based loader remains available. The existing `-config` argument will accept either a file or a directory.
- Legacy secrets in YAML or PostgreSQL JSON are rejected with an actionable message that names the setting but never reveals its value. Existing data is not edited or removed automatically; the operator moves secrets into `.env` and removes old copies.
- Cookie migration is copy-first: look for legacy files in `cookies/` relative to the process working directory and copy each missing account file into `DATA_DIR/cookies/`; retain originals and existing encrypted-cookie behavior. The existing service installer already sets its working directory to `DATA_DIR`, so that case keeps the same cookie location.
- `DATA_DIR` is the operator-controlled persistent path. File logs, when enabled, default to `DATA_DIR/logs`; console output remains available to Docker/systemd.
- The repository's `AGENTS.md` asks for English documentation, while the user explicitly requires a Russian README. The README will follow the user's explicit requirement; other new operator/developer docs will remain English unless requested otherwise.
- No live Twitch validation is planned without an authorized test-account flow. Source, unit tests, build, and packaging checks will be used instead.

## Approaches Considered

1. **Keep per-account YAML and only adjust deployment paths.** Smallest change and no config transition, but it does not satisfy the requested single `config.yaml`.
2. **Use one `config.yaml` with an accounts list and retain directory fallback.** Matches the requirement while keeping existing deployments usable and avoiding file deletion. **Selected**, because it meets the requested format with the least migration risk.
3. **Replace the directory format and remove old loading.** Simplifies the final code, but breaks existing configuration and risks requiring manual recovery. Rejected.

## Design

### Configuration

- Introduce a top-level configuration document with `accounts`, each item carrying an explicit `username` and the current account settings.
- Keep existing per-account configuration as a fallback when the selected path is a directory or the default `config.yaml` is absent.
- Update the file watcher to detect changes to either the single file or legacy directory. In single-file mode, validate the full account list before applying any changes; a malformed or invalid account leaves the last-known-good set running. Keep legacy directory reload behavior unchanged.
- Keep the current DB-backed configuration mode intact.
- Remove secrets from YAML/JSON decoding and serialization, detect secret-bearing legacy input before accepting it, and keep environment overrides as the only source. Do not expose secret values through DB config APIs.
- Preserve per-account environment overrides and global fallbacks. YAML examples contain names and settings, not credential values.
- Adapt the embedded editor's list/read/create/update/delete operations to operate on account entries in `config.yaml`. Keep its current localhost-only binding and legacy-directory behavior. Validate the complete document before an atomic save, and never copy secret values back into YAML.
- Ignore the root `config.yaml` and `data/` in Git; continue tracking a non-secret `config.yaml.example`.

### Persistent data and shutdown

- Resolve the default data directory to `./data`, with `DATA_DIR` overriding it.
- Resolve cookies, streak records, telemetry instance state, and optional file logs beneath that directory.
- Preserve existing relative `cookies/` files by copying them from the process working directory into the new location only if the destination is missing; do not overwrite or remove the source.
- Keep the existing SIGINT/SIGTERM flow and verify that miners stop and the HTTP server shuts down within the configured timeout.

### VPS packaging

- Change Docker Compose's default to build the checked-out source, while retaining an explicit image override for operators who prefer a published image.
- Mount the single config file read-only, mount persistent storage at `/data`, load `.env`, and retain `restart: unless-stopped`.
- Add `/healthz` while preserving `/health`; point the Compose probe at `/healthz`.
- Adapt `tools/install-service.sh` and its deployment documentation for the single config file and persistent data path. Keep its existing systemd/OpenRC behavior.
- Keep the standalone config editor bound to localhost; public password-protected dashboard editing remains a Stage 3 feature.
- Add `DEPLOY.md` with a short transfer checklist, including safely copying existing cookie files and reusing the same cookie-encryption key through the environment file.
- Update README usage instructions in Russian, keeping the existing license and attribution.

## Verification

- Add tests first for single-file parsing, legacy directory loading, explicit username handling, strict environment-only secrets, file-change reload behavior, cookie copy migration, editor CRUD in both modes, and `/healthz` compatibility.
- Run `gofmt`, `go test ./...`, `go vet ./...`, and the repository's configured linter when available; build the executable.
- Validate Docker Compose configuration and build the container if the tools are available in the environment.
- Run shell syntax checks on the installer and verify default paths, `.gitignore`, and example configs.
- Do not claim successful live Twitch authorization, a 24-hour run, or a clean-VPS transfer unless those checks are actually performed.

## Builder Decisions

- Preserve backward compatibility instead of deleting the per-account directory loader.
- Leave optional PostgreSQL storage external; do not convert it to a local database.
- Keep the old `/health` path as an alias.
- Treat the Russian README requirement as an explicit exception to the repository's English-only documentation note.
- Reject legacy secret-bearing configuration without printing or automatically deleting secret values; require operators to move them into `.env`.
- Make single-file reload all-or-nothing while keeping legacy directory reload semantics unchanged.
- Search for legacy cookies relative to the process working directory and copy only missing account files.
- Adapt the existing editor instead of dropping its single-file-mode capability; keep it local-only.
