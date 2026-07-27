# infra/

Two independent branches. `deploy/` targets the one real GPU node this repo
has; `sim/` targets no hardware at all and tests the control plane's
*scheduling machinery* at node counts `deploy/` can't reach. They don't call
into each other today — see the gap noted below.

```mermaid
flowchart TD
    subgraph deploy["infra/deploy/  — real single-GPU node, ✅"]
        direction TB
        CP["controlplane/<br/>kueue.yaml · gpu-timeslicing.yaml<br/>gates: does a hotpath pod get the GPU?"]
        HP["hotpath/<br/>00-namespace → 40-redis-kvindexer<br/>vLLM · InferencePool+EPP · Gateway"]
        OBS["observability/<br/>(empty — DCGM → Prometheus → Grafana, planned)"]
        CP -->|"admits pods onto"| HP
        HP -.->|"metrics, not yet wired"| OBS
    end

    subgraph sim["infra/sim/kwok/  — no GPU, no cloud spend, 🧪"]
        direction TB
        NODES["gen-nodes.sh / nodes.yaml<br/>fake N virtual GPU nodes"]
        LOAD["gen-workload.sh<br/>GPU-requesting pods"]
        SCHED["real kube-scheduler + real apiserver<br/>(kwokctl binary runtime)"]
        MEASURE["measure.sh · ✅ harness<br/>pods/s, apiserver RSS<br/>(numbers themselves 🧪 modeled)"]
        CL2["clusterloader2/<br/>📄 fuller config, not run"]
        NODES --> SCHED
        LOAD --> SCHED
        SCHED --> MEASURE
        SCHED -.-> CL2
    end

    HP -.->|"NOT wired today —<br/>sim bypasses Kueue entirely"| sim
```

## Why two branches, not one

| | `deploy/` | `sim/kwok/` |
|---|---|---|
| Hardware | 1 real GPU node | none — fake nodes, fake kubelet |
| Scale | 1 namespace, 2 replicas | 100s–1000s of virtual nodes |
| Question answered | Does the real hot path + admission work? | Does the raw scheduler/apiserver hold up at scale? |
| Kueue involved? | Yes — gates every pod | **No** — pods hit the scheduler directly |
| Evidence tier | ✅ real | 🧪 modeled (harness itself ✅ ran) |

The naming overlap ("control plane" in both) is the usual source of
confusion: `deploy/controlplane/` is *admission policy for the GPU you have*;
`sim/kwok/` is *scale-testing the scheduler you'd have at 1,000 nodes*.
Neither currently exercises the other — the sim's workload has no
`LocalQueue`, so it never touches the Kueue config next door. Wiring Kueue
into the KWOK cluster (so the sim also proves *admission* holds up at scale,
not just raw scheduling throughput) is a documented gap, not done yet.

## Read next

- [deploy/controlplane/README.md](deploy/controlplane/README.md)
- [sim/kwok/README.md](sim/kwok/README.md)
- [../docs/architecture.md](../docs/architecture.md) — full hot-path / control-plane diagrams
- [../docs/SPEC.md](../docs/SPEC.md) — component/version/evidence-tier matrix
