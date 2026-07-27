#!/usr/bin/env bash
# Copyright 2026 Hitesh Kumar Sahu — https://hiteshsahu.com
# SPDX-License-Identifier: Apache-2.0
#
# Whole-app dev helper — backend (Go BFF, backend/bff/) and frontend (React UI,
# frontend/) are kept as separate sections/commands below. Backend commands
# delegate to the Makefile so the logic lives in one place; this script is
# the single entrypoint for both sides of the app plus the KWOK sim.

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
=== 1. 🌉 BACKEND (Go BFF)  ===
=== 2. 🖥️  FRONTEND (React) ===
=== 3. 🧹 CLEANUP           ===
=== 4. 🔎 TESTING AND ANALYSIS ===

Enter a number to see details:
HEREDOC

read -rn 1 option
echo ""; echo ""

case ${option} in
  0)
    echo "=== 🛠 PREREQUISITES ==="
    echo "🔍  check_tools       -- Check for go/node/npm (required) and kubectl/kwokctl (sim only)"
    echo "📦  setup             -- setup_backend + setup_frontend"
    echo "📦  setup_backend     -- go mod download"
    echo "📦  setup_frontend    -- npm install"
    ;;

  1)
    echo "=== 🌉 BACKEND (Go BFF, backend/bff) ==="
    echo "▶️  backend           -- Run the Go BFF on :8080 (or: make bff)"
    echo "🛑  stop_backend      -- Stop the Go BFF (kills the go-run wrapper + its compiled child)"
    echo "🏗️  build_backend     -- go build ./... build the backend for production (or: make build)"
    echo "📖  docs_backend      -- Regenerate Swagger docs from @-annotations (or: make docs)"
    ;;

  2)
    echo "=== 🖥️  FRONTEND (React UI, frontend/) ==="
    echo "▶️  frontend          -- Run the Vite dev server on :5173 (proxies /v1 to the BFF on :8080)"
    echo "🏗️  build_frontend    -- Type-check and build the frontend for production"
    ;;

  3)
    echo "=== 🧹 CLEANUP ==="
    echo "🧹  clean             -- Remove frontend node_modules and build output"
    ;;

  4)
    echo "=== 🔎 TESTING AND ANALYSIS ==="
    echo "🖥️  nodes <N>          -- Create N fake GPU nodes (8x nvidia.com/gpu each)"
    echo "📦  load <pods> <gpus> -- Schedule pods requesting GPUs; time it"
    echo "🧹  nodes clean        -- Delete the kwok cluster"
    echo "📡  status             -- Fleet status: control plane, nodes, pods, GPUs"
    ;;
  *)
    echo "Section $option does not exist"
    ;;
esac
}

# ---------------------------------------------------------------------------------------
# 0)                  === 🛠 PREREQUISITES ===
# ---------------------------------------------------------------------------------------
function check_tools() {
  log "🔍 Checking required tools..."

  for bin in go; do
    if command -v "$bin" >/dev/null 2>&1; then
      echo "✅ $bin found"
    else
      echo "❌ $bin not found — required for the backend. Please install it."
      exit 1
    fi
  done

  for bin in node npm; do
    if command -v "$bin" >/dev/null 2>&1; then
      echo "✅ $bin found"
    else
      echo "⚠️  $bin not found — only needed once frontend/ exists."
    fi
  done

  log "🔍 Sim-only tools (infra/sim/kwok/, see ./go nodes):"
  for bin in kubectl kwokctl; do
    if command -v "$bin" >/dev/null 2>&1; then
      echo "✅ $bin found"
    else
      echo "⚠️  $bin not found — install it before running ./go nodes."
    fi
  done
  if command -v jq >/dev/null 2>&1; then
    echo "✅ jq found"
  else
    echo "⚠️  jq not found — ./go status falls back to python3 for GPU capacity math."
  fi
  # kwokctl's binary runtime (what nodes/load use) needs no container runtime,
  # so docker/podman are NOT required here — don't gate on them.
}

function setup_backend() {
  log "📦 Downloading backend (Go) dependencies..."
  go mod download
}

function setup_frontend() {
  if [ ! -d frontend ]; then
    log "⚠️  frontend/ doesn't exist yet — skipping npm install."
    return 0
  fi
  log "📦 Installing frontend dependencies..."
  (cd frontend && npm install)
}

function setup() {
  setup_backend
  setup_frontend
}

# ---------------------------------------------------------------------------------------
#  1)                === 🌉 BACKEND (Go BFF) ===
#  Delegates to the Makefile so the logic lives in one place.
# ---------------------------------------------------------------------------------------
function backend() {
  log "🌉 Starting the Go BFF on :8080 (Ctrl-C to stop)..."
  make bff
}

function build_backend() {
  log "🏗️  Building the Go BFF..."
  make build
}

# `go run` (what `backend`/`make bff` uses) forks a compiled child process
# under a different PID — killing the wrapper alone leaves the child holding
# the port. This kills both, by pattern rather than by a saved PID.
function stop_backend() {
  log "🛑 Stopping the Go BFF..."
  local pids
  pids="$( { pgrep -f 'go run \./backend/bff'; pgrep -x bff; } 2>/dev/null | sort -u || true )"
  if [ -z "$pids" ]; then
    echo "  (nothing running)"
    return 0
  fi
  kill $pids 2>/dev/null || true
  sleep 1
  kill -9 $pids 2>/dev/null || true
  echo "  stopped: $(echo "$pids" | tr '\n' ' ')"
}

function docs_backend() {
  log "📖 Regenerating Swagger docs from backend/bff/main.go annotations..."
  make docs
}

# ---------------------------------------------------------------------------------------
#  2)                === 🖥️  FRONTEND (React UI) ===
# ---------------------------------------------------------------------------------------
function frontend() {
  if [ ! -d frontend ]; then
    log "⚠️  frontend/ doesn't exist yet — nothing to run."
    return 0
  fi
  log "🖥️  Starting the Vite dev server on :5173 (Ctrl-C to stop)..."
  log "    Run \`./go backend\` in another terminal for it to proxy to."
  (cd frontend && npm run dev)
}

function build_frontend() {
  if [ ! -d frontend ]; then
    log "⚠️  frontend/ doesn't exist yet — nothing to build."
    return 0
  fi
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
#  4)                === 🔎 TESTING AND ANALYSIS ===
#  Thin wrappers over the `sim-*` Makefile targets (infra/sim/kwok/) — the logic lives
#  there so this script and `make` never drift out of sync.
# ---------------------------------------------------------------------------------------
function nodes() {
  if [ "${1:-}" = "clean" ]; then
    log "🧹 Tearing down the KWOK sim cluster..."
    make sim-down
    return 0
  fi

  local n="${1:?usage: ./go nodes <N>|clean}"
  log "🖥️  Creating $n fake GPU nodes (8x nvidia.com/gpu each)..."
  KWOK_NODES="$n" make sim-up
}

function load() {
  local pods="${1:?usage: ./go load <pods> <gpus>}"
  local gpus="${2:?usage: ./go load <pods> <gpus>}"
  log "📦 Scheduling $pods pods requesting $gpus GPU(s) each..."
  KWOK_PODS="$pods" KWOK_GPUS_PER_POD="$gpus" make sim-load
}

# status is read-only and shouldn't abort the whole script on a partial
# failure (e.g. cluster half-up) — every kubectl call below is guarded.
function status() {
  # Makefile's KWOK_CLUSTER is the single source of truth — ask it instead of
  # hardcoding a second default here. KWOK_CLUSTER_NAME still lets you override.
  local cluster="${KWOK_CLUSTER_NAME:-$(make -s print-cluster)}"
  local kubeconfig="/tmp/${cluster}.kubeconfig"
  local ctx="kwok-${cluster}"

  log "📡 Fleet status — cluster: ${cluster}"

  if [ ! -f "$kubeconfig" ]; then
    echo "❌ No kubeconfig at ${kubeconfig}. Run ./go nodes <N> first."
    return 1
  fi

  echo "⚙️  Control plane (binary runtime processes):"
  for comp in etcd kube-apiserver kube-controller-manager kube-scheduler kwok-controller; do
    if pgrep -f "clusters/${cluster}/bin/${comp}" >/dev/null 2>&1; then
      echo "  ✅ ${comp}"
    else
      echo "  ❌ ${comp} not running"
    fi
  done

  echo ""
  if ! KUBECONFIG="$kubeconfig" kubectl --context "$ctx" get --raw /healthz >/dev/null 2>&1; then
    echo "❌ apiserver unreachable — cluster may be down."
    return 1
  fi
  echo "✅ apiserver reachable"

  echo ""
  echo "🖥️  Nodes:"
  local node_json total ready gpu_cap
  node_json=$(KUBECONFIG="$kubeconfig" kubectl --context "$ctx" get nodes -l type=kwok -o json 2>/dev/null || echo '{"items":[]}')
  total=$(echo "$node_json" | python3 -c "import json,sys; print(len(json.load(sys.stdin)['items']))")
  ready=$(KUBECONFIG="$kubeconfig" kubectl --context "$ctx" get nodes -l type=kwok --no-headers 2>/dev/null | { grep -c ' Ready' || true; })
  if command -v jq >/dev/null 2>&1; then
    gpu_cap=$(echo "$node_json" | jq '[.items[].status.allocatable["nvidia.com/gpu"] // "0" | tonumber] | add')
  else
    gpu_cap=$(echo "$node_json" | python3 -c "
import json, sys
d = json.load(sys.stdin)
print(sum(int(n['status'].get('allocatable', {}).get('nvidia.com/gpu', 0)) for n in d['items']))
")
  fi
  echo "  ${ready:-0}/${total:-0} Ready, ${gpu_cap:-0} GPUs allocatable"

  echo ""
  echo "📦 Pods (default ns, app=glasshouse-sim-load — from ./go load):"
  local pod_total pod_scheduled
  pod_total=$(KUBECONFIG="$kubeconfig" kubectl --context "$ctx" get pods -l app=glasshouse-sim-load --no-headers 2>/dev/null | wc -l | tr -d ' ')
  pod_scheduled=$(KUBECONFIG="$kubeconfig" kubectl --context "$ctx" get pods -l app=glasshouse-sim-load --field-selector=spec.nodeName!='' --no-headers 2>/dev/null | wc -l | tr -d ' ')
  if [ "${pod_total:-0}" -eq 0 ]; then
    echo "  (none yet — run ./go load <pods> <gpus>)"
  else
    echo "  ${pod_scheduled}/${pod_total} scheduled"
  fi

  echo ""
  echo "📊 Observability: not part of this sim — kubernetes/observability/ (DCGM/Prometheus/Grafana) targets the real GPU node, not KWOK's fake ones."
}

# -----------------------------
# Dispatch
# -----------------------------
if [ $# -eq 0 ]; then
  help
else
  "$@"
fi
