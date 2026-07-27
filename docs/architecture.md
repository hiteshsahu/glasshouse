# Architecture

Two planes: the **hot path** (per-request, per-token — must be fast) and the
**control plane** (decides whether pods get GPUs and how many replicas exist —
never touches an individual request). Every node below carries its evidence
tier from [SPEC.md](SPEC.md): ✅ real (measured on the single-GPU node),
🧪 simulated (KWOK), 📄 design (argued, not benchmarked).

## Request hot path

```mermaid
flowchart TD
    UI["React UI<br/>📄 design"] -->|"POST /v1/chat/completions<br/>(SSE)"| BFF
    BFF["Chat BFF (Go)<br/>backend/bff · ✅"] -->|"proxies, tags<br/>X-Glasshouse-*"| GW

    GW["Envoy Gateway<br/>Gateway API · ✅"] -->|"ext-proc"| EPP

    subgraph pool["InferencePool (inference.networking.k8s.io/v1)"]
        EPP["GIE Endpoint Picker<br/>✅<br/>scores: KV-prefix match,<br/>queue depth, KV util, LoRA"]
        R1["vLLM replica A<br/>✅"]
        R2["vLLM replica B<br/>✅"]
        EPP -. "score & route" .-> R1
        EPP -. "score & route" .-> R2
    end

    KV[("Redis<br/>KV-cache indexer<br/>✅")] <-. "prefix ownership" .-> EPP

    R1 --> GPU1[("GPU HBM<br/>paged KV cache<br/>✅")]
    R2 --> GPU2[("GPU HBM<br/>paged KV cache<br/>✅")]

    style UI fill:#eee,stroke:#999,stroke-dasharray: 4 3
```

**Why it's not round-robin.** The Gateway hands endpoint selection to the EPP
instead of load-balancing itself. The EPP scores replicas so a request lands
on the replica that already holds its prompt's KV-cache prefix — skipping
prefill on the shared segment. Measured effect:
[experiments/prefix-routing/](../experiments/prefix-routing/).

**KServe + llm-d** (✅ single-node / 📄 disaggregated) sit between the
InferencePool and the raw `vllm/vllm-openai` containers in `infra/deploy/hotpath/` —
owning lifecycle, autoscaling, scale-to-zero, and canary, and (at scale)
disaggregated prefill/decode via NIXL. The Deployment in
`infra/deploy/hotpath/10-vllm.yaml` is the verifiable stand-in used here; swap in an
`LLMInferenceService` once the managed path is wired.

## Control plane (off the hot path)

```mermaid
flowchart TB
    subgraph admission["Admission — gates pods, never routes a request"]
        RF["ResourceFlavor<br/>gpu-a10g · ✅"] --> CQ["ClusterQueue<br/>quota + cohort · ✅"]
        CQ --> LQ["LocalQueue<br/>glasshouse-lq · ✅"]
    end

    subgraph gpu["GPU enablement"]
        OP["NVIDIA GPU Operator<br/>✅"] --> TS["Time-slicing<br/>✅ (A10G/T4, no isolation)"]
        OP -.-> MIG["MIG partitioning<br/>📄 (needs A100/H100)"]
    end

    LQ --> Pods["Serving pods<br/>(vLLM replicas)"]
    TS --> Pods

    Pods --> HPA["Custom-metrics autoscaler<br/>✅<br/>KV-cache util / queue depth<br/>(never CPU)"]

    Pods --> DCGM["DCGM Exporter<br/>✅"] --> Prom["Prometheus<br/>✅"] --> Graf["Grafana (gpulens)<br/>✅"]
```

**Kueue** decides *whether a pod gets a GPU*; **the EPP decides which already-running
replica serves a request**. Conflating the two is the most common mistake in
this kind of stack — they never share a code path here.

## Simulated at scale (🧪, no GPU needed)

```mermaid
flowchart TD
    KWOK["kwokctl binary runtime<br/>🧪"] --> Nodes["N virtual GPU nodes<br/>infra/sim/kwok/gen-nodes.sh"]
    Nodes --> Sched["real kube-scheduler<br/>+ real apiserver"]
    Load["GPU-requesting pods<br/>infra/sim/kwok/gen-workload.sh"] --> Sched
    Sched --> Metrics["pods/s, apiserver RSS<br/>infra/sim/kwok/measure.sh · ✅ harness<br/>(numbers themselves are 🧪 modeled)"]
```

The scheduler and apiserver are real; only the nodes and kubelets are faked.
See [infra/sim/kwok/README.md](../infra/sim/kwok/README.md) for the measured run and its
caveats — including the `pods:` allocatable gotcha that silently stalls every
pod at `Pending` if you miss it.

## What each plane is *not*

- The Gateway/EPP never decide admission — a replica can be scored and chosen
  by the EPP only if Kueue already let its pod exist.
- Kueue never inspects a request body or routes traffic — it sees Pods, not
  HTTP.
- The KWOK sim never runs a real GPU or a real engine — it validates
  control-plane *behavior* (scheduling throughput, apiserver memory) at node
  counts this repo can't rent, not inference performance.
