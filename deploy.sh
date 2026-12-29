#!/usr/bin/env bash
# Copies build/inkgammon to the tablet's AppLoad folder over SSH, on Linux and
# macOS; uploads a settings file only when one is named. Close InkGammon on
# the tablet first. The steps are the shared module's deploy-app.sh.
#
#   ./deploy.sh <tablet address> [settings file]
set -euo pipefail
[ "$#" -ge 1 ] || { echo 'Usage: ./deploy.sh <tablet address> [settings file]'; exit 1; }
here=$(cd "$(dirname "$0")" && pwd)
common=$("$here/common.sh")
exec "$common/deploy-app.sh" "$here" inkgammon inkgammon "$1" "${2:-}"
