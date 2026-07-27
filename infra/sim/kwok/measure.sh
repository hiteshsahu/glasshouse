#!/usr/bin/env bash
# Minimal scheduling-throughput + apiserver-memory harness for the KWOK sim.
# This is NOT a substitute for ClusterLoader2 (see clusterloader2/config.yaml
# for the fuller measurement set) — it's a dependency-free harness that only
# needs kubectl, for when CL2 isn't installed. 🧪 modeled numbers either way.
#
# Usage: KUBECONFIG=<path> measure.sh <replicas> [gpus-per-pod] [cluster-name]
set -euo pipefail

REPLICAS="${1:?usage: measure.sh <replicas> [gpus-per-pod] [cluster-name]}"
GPUS="${2:-1}"
CLUSTER="${3:-glasshouse-sim}"
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo ">> applying Deployment with $REPLICAS replicas requesting $GPUS GPU(s) each"
start=$(date +%s.%N)
"$DIR/gen-workload.sh" "$REPLICAS" "$GPUS" | kubectl apply -f - >/dev/null

echo ">> waiting for all replicas to report PodScheduled"
while true; do
  scheduled=$(kubectl get pods -l app=glasshouse-sim-load -o json |
    python3 -c "
import json, sys
d = json.load(sys.stdin)
print(sum(1 for p in d['items']
          if any(c.get('type') == 'PodScheduled' and c.get('status') == 'True'
                 for c in p.get('status', {}).get('conditions', []))))
")
  echo "  scheduled: $scheduled/$REPLICAS"
  [ "$scheduled" -ge "$REPLICAS" ] && break
  sleep 1
done
end=$(date +%s.%N)

elapsed=$(echo "$end - $start" | bc)
rate=$(echo "$REPLICAS / $elapsed" | bc -l)
printf ">> scheduled %d pods in %.2fs  (%.1f pods/s)\n" "$REPLICAS" "$elapsed" "$rate"

echo ">> apiserver RSS (binary runtime, this host)"
ps aux | grep "[k]wok/clusters/$CLUSTER/bin/kube-apiserver" |
  awk '{sum+=$6} END{if (NR>0) printf "  %.0f MiB\n", sum/1024; else print "  (process not found — running against a remote/non-binary cluster?)"}'

kubectl delete deployment glasshouse-sim-load >/dev/null 2>&1 || true
