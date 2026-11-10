#!/bin/bash
# runs as root on every boot; only does work on a fresh VM
set -euo pipefail

if ! command -v docker >/dev/null; then
  curl -fsSL https://get.docker.com | sh
fi
systemctl enable --now docker
