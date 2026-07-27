#!/usr/bin/env bash
# Generate <count> virtual GPU nodes for the KWOK control-plane scale sim.
# Prints manifests to stdout — pipe into `kubectl apply -f -`.
#
# Usage: gen-nodes.sh <count> [gpus-per-node] [gpu-product]
set -euo pipefail

COUNT="${1:?usage: gen-nodes.sh <count> [gpus-per-node] [gpu-product]}"
GPUS="${2:-8}"
GPU_PRODUCT="${3:-NVIDIA-T4}"

for i in $(seq 0 $((COUNT - 1))); do
  cat <<EOF
apiVersion: v1
kind: Node
metadata:
  name: kwok-gpu-node-$i
  labels:
    type: kwok
    nvidia.com/gpu.product: $GPU_PRODUCT
  annotations:
    kwok.x-k8s.io/node: fake
spec:
  taints:
    - key: kwok.x-k8s.io/node
      value: fake
      effect: NoSchedule
status:
  allocatable:
    cpu: "32"
    memory: 128Gi
    pods: "110"
    nvidia.com/gpu: "$GPUS"
  capacity:
    cpu: "32"
    memory: 128Gi
    pods: "110"
    nvidia.com/gpu: "$GPUS"
  nodeInfo:
    kubeletVersion: fake
---
EOF
done
