#!/usr/bin/env bash
# Copyright 2026 Hitesh Kumar Sahu — https://hiteshsahu.com
# SPDX-License-Identifier: Apache-2.0
#
# Frontend-only dev helper. The BFF is Go now (cmd/bff/) — run it via
# `make bff` (see Makefile), not this script. This script scaffolds and
# drives the future React UI in frontend/, which talks to the BFF at :8080.

set -e
set -o pipefail

# -----------------------------
# Config
# -----------------------------
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

cd "$ROOT_DIR"

log() { echo -e "$@"; }

# -----------------------------
# HELP / HINT (Interactive)
# -----------------------------
help() {
cat <<HEREDOC
Usage: ./go <command> [options]

Commands:
=== 0. 🛠 PREREQUISITES     ===
=== 1. 💻 LOCAL DEVELOPMENT ===
=== 2. 🧪 BUILD             ===
=== 3. 🧹 CLEANUP           ===
=== 4. 🧪 SIMULATION        ===

Note: the backend (Go BFF, cmd/bff/) is run with \`make bff\`, not this script.

Enter a number to see details:
HEREDOC

read -rn 1 option
echo ""; echo ""

case ${option} in
  0)
    echo "=== 🛠 PREREQUISITES ==="
    echo "📦  setup             -- Install frontend (npm) dependencies"
    ;;

  1)
    echo "=== 💻 LOCAL DEVELOPMENT ==="
    echo "🖥️  frontend          -- Run the Vite dev server on :5173 (proxies /v1 to the Go BFF on :8080)"
    ;;

  2)
    echo "=== 🧪 BUILD ==="
    echo "🏗️  build             -- Type-check and build the frontend for production"
    ;;

  3)
    echo "=== 🧹 CLEANUP           ==="
    echo "🧹  clean             -- Remove node_modules and build output"
    ;;

  4)
    echo "=== 🧪 SIMULATION ==="
    echo "🌐  sim_up            -- Start the KWOK control-plane sim (200 virtual GPU nodes)"
    echo "📈  sim_load          -- Schedule 500 GPU-requesting pods, report pods/s + apiserver RSS"
    echo "🧹  sim_down          -- Tear down the KWOK sim cluster"
    ;;
  *)
    echo "Section $option does not exist"
    ;;
esac
}

# ---------------------------------------------------------------------------------------
# 0)                  === 🛠 PREREQUISITES ===
# ---------------------------------------------------------------------------------------
function setup() {
  log "📦 Installing frontend dependencies..."
  (cd frontend && npm install)
}

# ---------------------------------------------------------------------------------------
#  1)                === 💻 LOCAL DEVELOPMENT ===
# ---------------------------------------------------------------------------------------
function frontend() {
  log "🖥️  Starting the Vite dev server on :5173 (Ctrl-C to stop)..."
  log "    Run \`make bff\` in another terminal for it to proxy to."
  (cd frontend && npm run dev)
}

# ---------------------------------------------------------------------------------------
#  2)                === 🧪 BUILD ===
# ---------------------------------------------------------------------------------------
function build() {
  log "🏗️  Type-checking and building the frontend..."
  (cd frontend && npm run build)
}

# ---------------------------------------------------------------------------------------
#  3)                === 🧹 CLEANUP ===
# ---------------------------------------------------------------------------------------
function clean() {
  log "🧹 Cleaning build artifacts..."
  rm -rf frontend/node_modules frontend/dist
}

# ---------------------------------------------------------------------------------------
#  4)                === 🧪 SIMULATION ===
#  Thin wrappers over the `sim-*` Makefile targets (sim/kwok/) — the logic lives
#  there so this script and `make` never drift out of sync.
# ---------------------------------------------------------------------------------------
function sim_up() {
  log "🌐 Starting the KWOK control-plane sim..."
  make sim-up
}

function sim_load() {
  log "📈 Scheduling load against the KWOK sim..."
  make sim-load
}

function sim_down() {
  log "🧹 Tearing down the KWOK sim..."
  make sim-down
}

# -----------------------------
# Dispatch
# -----------------------------
if [ $# -eq 0 ]; then
  help
else
  "$@"
fi
