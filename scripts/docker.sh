#!/usr/bin/env bash

set -euo pipefail

# Work from the project root, so the script runs from any folder.
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# On a Podman PC, docker compose talks to the Podman socket. Start it (no sudo).
if command -v podman >/dev/null 2>&1; then
	systemctl --user start podman.socket || echo "Warning: could not start podman.socket" >&2
fi

docker compose up --build -d

echo "Open http://localhost:3000"
