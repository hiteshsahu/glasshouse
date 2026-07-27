# infra/

Just `sim/kwok/` now — `terraform/`, `ansible/`, and `kubernetes/` (the real
GPU node's provisioning, configuration, and manifests) all live at the repo
root, matching the `Nvidia-Super-Pod` sibling project's structure. `sim/` has
no analog there, so it stays here on its own.

## What sim/kwok/ is (and isn't)

`sim/kwok/` targets no hardware at all — it tests the control plane's
*scheduling machinery* at node counts the real GPU node can't reach:
hundreds of fake nodes, a real kube-scheduler and apiserver
(`kwokctl --runtime binary`), and a harness (`measure.sh`) reporting
scheduling throughput and apiserver memory. 🧪 modeled numbers, ✅ harness
that actually ran — see [sim/kwok/README.md](sim/kwok/README.md).

It is **not** the same thing as `kubernetes/controlplane/` (Kueue +
GPU time-slicing for the real node), despite both saying "control plane."
`kubernetes/controlplane/` is admission policy for the one real GPU you have;
`sim/kwok/` is scale-testing the scheduler you'd have at 1,000 nodes. Neither
currently exercises the other — the sim's workload has no `LocalQueue`, so it
never touches Kueue. Wiring Kueue into the KWOK cluster (so the sim also
proves *admission* holds up at scale, not just raw scheduling throughput) is
a documented gap, not done yet.

## Read next

- [sim/kwok/README.md](sim/kwok/README.md)
- [../kubernetes/controlplane/README.md](../kubernetes/controlplane/README.md)
- [../docs/architecture.md](../docs/architecture.md) — full hot-path / control-plane diagrams
- [../docs/SPEC.md](../docs/SPEC.md) — component/version/evidence-tier matrix
