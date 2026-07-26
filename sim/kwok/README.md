# 🧪 KWOK control-plane scale simulation

Run virtual GPU nodes with no real hardware to measure control-plane behavior
(scheduling throughput, apiserver memory) — the ghostfleet approach. These
numbers are **modeled**, and confounded artifacts are labeled as such (e.g. an
API p99 that pins to a histogram bucket ceiling is a measurement artifact, not
real latency).

## Files

- `nodes.yaml` — one virtual GPU node, for a quick smoke test.
- `gen-nodes.sh <count> [gpus-per-node]` — generates `count` virtual GPU nodes
  (prints YAML to stdout).
- `gen-workload.sh <replicas>` — generates a Deployment of GPU-requesting pods
  to schedule onto them.
- `measure.sh <replicas> [cluster-name]` — ✅ **runs today**: applies the
  workload, polls until every pod is `PodScheduled`, and reports pods/s and
  apiserver RSS. Dependency-free (kubectl + python3 + bc only).
- `clusterloader2/` — 📄 the fuller CL2 config (API latency percentiles, pod
  startup latency) for when you have ClusterLoader2 built. Not run as part of
  this repo — `measure.sh` is the harness that actually did.

## Run it

Needs `kwokctl` (no Docker required — the `binary` runtime runs etcd /
kube-apiserver / kube-scheduler / kwok-controller as native processes):

```bash
kwokctl create cluster --name glasshouse-sim --runtime binary
kwokctl --name glasshouse-sim get kubeconfig > /tmp/glasshouse-sim.kubeconfig
export KUBECONFIG=/tmp/glasshouse-sim.kubeconfig

./gen-nodes.sh 200 8 | kubectl apply -f -     # 200 virtual A10G nodes, 8 GPUs each
./measure.sh 500                              # schedule 500 GPU-requesting pods

kwokctl delete cluster --name glasshouse-sim
```

## Sample result — 🧪 modeled, this repo's actual run

200 virtual nodes (8 GPUs each = 1,600 schedulable "GPUs"), 500 pods, binary
runtime on a single laptop (not a real control-plane host — see caveat below):

```
scheduled 500 pods in 24.28s  (20.6 pods/s)
apiserver RSS: 314 MiB
```

(Reproduce with `make sim-up && make sim-load && make sim-down` from the repo root.)

**Caveat — read before citing this number.** This ran on one laptop process,
sharing CPU with everything else on the machine, not a dedicated control-plane
node. Scheduling throughput here reflects *this host's* contention, not a
clean measurement of kube-scheduler's ceiling. Use it to validate the harness
and the mechanism (KWOK nodes really do exercise the real scheduler and
apiserver), not as a scheduler-performance benchmark — rerun on a dedicated
box before citing an absolute pods/s number.

## Gotcha this repo hit

`kubectl apply` does **not** update the `.status` subresource on an existing
Node — only `spec`/`metadata`. If you edit a node's `status.allocatable` (e.g.
adding `pods:`) and the node already exists, `apply` silently no-ops the
status change and every pod schedule fails with `0/N nodes are available: N
Too many pods` (allocatable pods defaults to 0 if unset). Delete and recreate
the nodes after changing `status`, don't just re-apply.

Do not present any of these numbers alongside the ✅ single-GPU hot-path
numbers without the 🧪 label.
