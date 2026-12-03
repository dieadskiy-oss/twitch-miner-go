#!/usr/bin/env bash
# Reuse the established systemd/OpenRC installer.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec bash "${ROOT}/tools/install-service.sh" "$@"
