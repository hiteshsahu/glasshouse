# Observability

DCGM Exporter → Prometheus → Grafana, plus vLLM's own `/metrics` (TTFT, ITL,
KV-cache utilization, running/waiting request counts — the numbers
`docs/SPEC.md` calls out). Separate `monitoring` namespace: not gated by
Kueue, not part of the request hot path.

## Evidence tier

📄 Written and validated against the real charts (`helm template` against
both pinned versions — see the comments in each `values.yaml` for exactly
what was checked and against which chart version), **not applied to a real
cluster**. Same boundary as `terraform/`/`ansible/`: costs a real GPU node to
actually run.

One real correction made while validating: `dcgm-exporter`'s chart isn't in
the `helm.ngc.nvidia.com/nvidia` repo (checked via `helm search repo` this
session — not found there) — it's `gpu-helm-charts` from
`https://nvidia.github.io/dcgm-exporter/helm-charts`, which is what's actually
in the install commands below.

## Layout

```
00-namespace.yaml              # monitoring namespace
prometheus/values.yaml         # kube-prometheus-stack (Prometheus + Grafana + node-exporter)
dcgm-exporter/values.yaml      # GPU hardware metrics
vllm-servicemonitor.yaml       # wires vLLM's /metrics into Prometheus (apply
                                # AFTER kube-prometheus-stack — needs its CRD)
grafana/dashboards/
  glasshouse-inference.json    # 7-panel dashboard: GPU util/mem/temp/power,
                                # KV-cache %, TTFT p50/p99, running/waiting
                                # requests, token throughput
```

## Install

```bash
make deploy-observability
```

Or step by step:

```bash
kubectl apply -f 00-namespace.yaml

helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo add gpu-helm-charts https://nvidia.github.io/dcgm-exporter/helm-charts
helm repo update

helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace monitoring --version 58.7.2 \
  -f prometheus/values.yaml --wait --timeout=10m

helm install dcgm-exporter gpu-helm-charts/dcgm-exporter \
  --namespace monitoring --version 4.8.2 \
  -f dcgm-exporter/values.yaml --wait

# Needs kube-prometheus-stack's ServiceMonitor CRD — apply after, not before.
kubectl apply -f vllm-servicemonitor.yaml

# Loads the dashboard via Grafana's ConfigMap sidecar (prometheus/values.yaml
# already enables it, watching for the grafana_dashboard: "1" label).
kubectl create configmap glasshouse-inference-dashboard -n monitoring \
  --from-file=glasshouse-inference.json=grafana/dashboards/glasshouse-inference.json \
  --dry-run=client -o yaml | kubectl label -f - --local -o yaml grafana_dashboard=1 | kubectl apply -f -
```

Grafana: NodePort `30300`, `admin` / `glasshouse-changeme` (change this before
exposing it beyond your own machine — `prometheus/values.yaml`'s
`grafana.adminPassword`).

## Versions — re-verify before applying

`kube-prometheus-stack` moves fast: 58.7.2 is what's pinned (matches the
`Nvidia-Super-Pod` sibling project's pin, for consistency), but `helm search
repo prometheus-community/kube-prometheus-stack --versions` showed 87.19.2 as
latest this session — check before you install for real.

## GPU node label

`dcgm-exporter`'s `nodeSelector: {nvidia.com/gpu.present: "true"}` needs the
node labeled — nothing in `ansible/` does this yet (there's no GPU Operator /
GFD step here to do it automatically):

```bash
kubectl label node <node-name> nvidia.com/gpu.present=true
```
