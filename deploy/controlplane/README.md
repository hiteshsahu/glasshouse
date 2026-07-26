# Control plane (off the request hot path)

These components decide **whether pods get GPUs and how many replicas exist** —
they never route an individual request.

- `kueue.yaml` — quota/admission. `waitForPodsReady` in the Kueue config gives
  all-or-nothing (gang) admission for multi-replica pools.
- `gpu-timeslicing.yaml` — time-slicing on A10G/T4. MIG is design-tier only.
- Autoscaling (not shipped as a manifest here): scale serving on **KV-cache
  utilization / queue depth** via a custom-metrics adapter — never CPU.
