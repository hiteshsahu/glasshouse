#!/usr/bin/env bash
# Generate a Deployment of <replicas> GPU-requesting pods to drive scheduling
# load against the virtual nodes from gen-nodes.sh. Prints to stdout — pipe
# into `kubectl apply -f -`. kwok fakes the kubelet, so pods go straight to
# Running once scheduled — no image is ever pulled.
#
# Usage: gen-workload.sh <replicas> [gpus-per-pod]
set -euo pipefail

REPLICAS="${1:?usage: gen-workload.sh <replicas> [gpus-per-pod]}"
GPUS="${2:-1}"

cat <<EOF
apiVersion: apps/v1
kind: Deployment
metadata:
  name: glasshouse-sim-load
  namespace: default
spec:
  replicas: $REPLICAS
  selector:
    matchLabels: { app: glasshouse-sim-load }
  template:
    metadata:
      labels: { app: glasshouse-sim-load }
    spec:
      tolerations:
        - key: kwok.x-k8s.io/node
          operator: Exists
          effect: NoSchedule
      nodeSelector:
        type: kwok
      containers:
        - name: pause
          image: fake-pause
          resources:
            requests: { nvidia.com/gpu: "$GPUS" }
            limits: { nvidia.com/gpu: "$GPUS" }
EOF
