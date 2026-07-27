# Control plane (off the request hot path)

These components decide **whether pods get GPUs and how many replicas exist** —
they never route an individual request.

- `kueue.yaml` — quota/admission. `waitForPodsReady` in the Kueue config gives
  all-or-nothing (gang) admission for multi-replica pools.
- `gpu-timeslicing.yaml` — time-slicing on the T4. MIG is design-tier only.
  Just a `ConfigMap` — applying it alone does nothing. `make deploy-controlplane`
  also runs the `helm upgrade` that points the `nvdp` device-plugin release
  (installed by `ansible/playbooks/01-bootstrap-k8s.yml`) at it; that's what
  actually turns 1 GPU into 4 schedulable slices. Deliberately not a GPU
  Operator `ClusterPolicy` patch — this repo doesn't install GPU Operator,
  see `ansible/README.md` for why.
- Autoscaling (not shipped as a manifest here): scale serving on **KV-cache
  utilization / queue depth** via a custom-metrics adapter — never CPU.
