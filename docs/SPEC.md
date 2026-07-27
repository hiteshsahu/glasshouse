# Glasshouse — Technical Specification

Kubernetes-native LLM inference stack. This document pins the components, versions, hardware, and targets, and labels
every claim by how it was validated.

*Versions pinned as of 2026-07-26. Re-verify before publishing — these projects move fast.*

---

## Evidence tiers

Every component and number in this repo carries one of three labels. Nothing implies hardware it didn't run on.

| Tier             | Meaning                                                                                                                                            |
|------------------|----------------------------------------------------------------------------------------------------------------------------------------------------|
| ✅ **Real**       | Runs on the single-GPU node; numbers measured on that hardware.                                                                                    |
| 🧪 **Simulated** | Control-plane behavior modeled with KWOK / ClusterLoader2. Scale numbers are modeled, and labeled confounded where the measurement is an artifact. |
| 📄 **Design**    | Architecture and tradeoff argued, not benchmarked. Needs hardware this repo doesn't rent (multi-node, MIG-capable GPUs, RDMA fabric).              |

---

## Component & version matrix

| Layer                         | Component                                                                    | Version               | Tier                           |
|-------------------------------|------------------------------------------------------------------------------|-----------------------|--------------------------------|
| Orchestration                 | Kubernetes                                                                   | 1.34                  | ✅                              |
| Gateway (L7)                  | Envoy Gateway / Istio ≥1.28 / kgateway                                       | current               | ✅                              |
| Inference routing             | Gateway API Inference Extension (GIE) — InferencePool `v1`, EPP              | GA (IGW chart v1.5.0) | ✅                              |
| KV-aware routing              | EPP KVCacheAwareScorer + Redis KV-cache indexer                              | current               | ✅                              |
| Serving control plane         | KServe (LLMInferenceService / `llmisvc`)                                     | v0.19                 | ✅                              |
| Distributed serving           | llm-d                                                                        | v0.7 (CNCF Sandbox)   | ✅ (single-node) / 📄 (disagg.) |
| Engine (runnable)             | vLLM (PagedAttention, continuous batching)                                   | 0.x                   | ✅                              |
| Engine (design)               | TensorRT-LLM under Triton                                                    | —                     | 📄                             |
| Disaggregation orchestration  | NVIDIA Dynamo                                                                | —                     | 📄                             |
| Multi-component orchestration | NVIDIA Grove (PodClique / PodCliqueSet)                                      | —                     | 📄                             |
| Scheduling / quota            | Kueue (ClusterQueue, LocalQueue, ResourceFlavor, cohorts, TAS, DRA)          | v0.18.x               | ✅                              |
| GPU enablement                | Driver + CUDA (Ansible, hand-managed) + standalone NVIDIA device plugin (Helm) — deliberately NOT GPU Operator, see ansible/README.md | driver 580 · nvdp 0.19.3 | ✅ |
| GPU sharing                   | Time-slicing (nvdp device-plugin config, not GPU Operator) / DRA             | current               | ✅                              |
| GPU sharing (design)          | MIG partitioning                                                             | —                     | 📄                             |
| Observability                 | DCGM Exporter → Prometheus → Grafana                                         | current               | ✅                              |
| Load / SLO tooling            | GuideLLM, kube-burner                                                        | current               | ✅                              |

---

## Hardware profile

| Tier         | Substrate                                        | GPU             | Software stack                                                     | Notes                                                                                      |
|--------------|--------------------------------------------------|-----------------|--------------------------------------------------------------------|--------------------------------------------------------------------------------------------|
| ✅ Real       | AWS `g4dn.xlarge` Spot — extends nvidia-superpod | NVIDIA T4 16 GB | Ubuntu 24.04 · Driver 580 · CUDA 12.9 · Kubernetes 1.34 · vLLM 0.x | Single node. No MIG (T4 doesn't support it). Time-slicing only. No cross-node parallelism. |
| 🧪 Simulated | KWOK virtual cluster                             | none            | —                                                                  | 1k+ nodes / 8k+ virtual GPUs for control-plane scale (ghostfleet lineage).                 |
| 📄 Design    | Multi-node H100/H200 + NVLink + IB/RoCE/EFA      | H100 80 GB × N  | —                                                                  | Disaggregated prefill/decode, MIG isolation, tensor/pipeline parallel.                     |

**Why the split matters.** MIG needs A100/H100-class silicon, so on the T4 the honest sharing story is time-slicing (no
isolation — dev/bursty). Real disaggregated prefill/decode needs the KV cache to cross nodes over RDMA; on a single node
you can co-locate the roles but you can't demonstrate the fabric-dependent gain. Both are marked 📄, not faked.

---

## Request hot path (per request / per token)

**1. React UI + Chat BFF.** Captures the prompt, holds conversation history, applies the template, forms an
OpenAI-compatible `/v1/chat/completions` request, and streams tokens back (SSE).

**2. Envoy Gateway.** L7 ingress implementing the Gateway API. Instead of round-robin, it delegates endpoint selection
to the EPP via ext-proc.

**3. GIE Endpoint Picker (EPP).** The `InferencePool` (`inference.networking.k8s.io/v1`) groups the serving pods; the
EPP scores them on **KV-cache prefix match, queue depth, KV utilization, and loaded LoRA adapter**, then routes to the
best replica. Prefix-cache-aware scoring is enabled via `ENABLE_KVCACHE_AWARE_SCORER` with a Redis-backed KV-cache
indexer (`KVCACHE_INDEXER_REDIS_ADDR`). Optional Body-Based Routing (BBR) enables model-aware routing across pools on
one URL path.

**4. Serving replica (KServe + llm-d).** KServe's `LLMInferenceService` owns lifecycle, autoscaling, scale-to-zero, and
canary. llm-d provides distributed orchestration above the engine — KV-aware routing (co-designed with GIE), and, at
scale, disaggregated prefill/decode (📄) via NIXL and KV offload via LMCache.

**5. Engine — vLLM (✅).** PagedAttention + continuous (in-flight) batching so many requests share the GPU. Tuned via
`--gpu-memory-utilization`; exposes Prometheus metrics for the EPP to scrape. TensorRT-LLM under Triton is the 📄
alternative for kernel-level performance at scale.

**6. GPU + KV cache in HBM.** KV cache lives in HBM as paged blocks. On the real node the replica holds a full GPU or a
time-slice; MIG slices are 📄.

---

## Control plane (off the hot path)

**Kueue (v0.18.x).** ResourceFlavors map to GPU SKUs / (design) MIG profiles via node labels; ClusterQueues carry team
quota with cohorts for borrowing; LocalQueues per namespace; `waitForPodsReady` gives all-or-nothing (gang) admission
for multi-replica pools. Gates *pods getting GPUs* — never routes a request.

**GPU sharing.** The standalone NVIDIA device plugin (Helm, not GPU Operator) provisions time-slicing on the real
node via `kubernetes/controlplane/gpu-timeslicing.yaml`'s `ConfigMap`; DRA is the forward path. MIG is 📄.

**Autoscaling.** Serving scales on **KV-cache utilization / queue depth** via a custom-metrics adapter — never CPU.
Scale-to-zero trades cold-start latency for cost. Cold-start mitigation: warm checkpoint cache on local NVMe / fast RWX
volume.

---

## Observability & load

DCGM Exporter → Prometheus → Grafana (gpulens) for GPU + engine metrics (TTFT, ITL, KV utilization, GPU util). GuideLLM
and kube-burner drive SLO benchmarking and the control-plane scale runs.

---

## Targets & measured metrics

| Metric                                                | Where                                     | Tier       |
|-------------------------------------------------------|-------------------------------------------|------------|
| TTFT p50 / p99                                        | routing experiment (warm vs cold replica) | ✅ measured |
| Inter-token latency (ITL)                             | engine under continuous batching          | ✅ measured |
| Throughput (tok/s)                                    | single-GPU engine                         | ✅ measured |
| GPU / KV-cache utilization                            | DCGM + engine metrics                     | ✅ measured |
| Scheduling throughput (pods/s), apiserver mem @ scale | KWOK / ClusterLoader2                     | 🧪 modeled |
| Disaggregation TTFT gain over RDMA                    | —                                         | 📄 design  |

---

## Model choice (fits the real GPU)

Small model with room left for KV cache so the batching and prefix-cache effects are visible — e.g. a 1–3B model (
Qwen2.5-1.5B/3B, Llama-3.2-1B/3B) on the T4, or 7–8B at INT4/FP8 if memory allows. Goal is headroom for the KV cache,
not maximum model size.

---

## Reproducibility boundary

Runnable parts (✅)
- ship real `helm install` / `kubectl apply` commands.

Simulated parts (🧪) 
- ship the KWOK manifests and the methodology. 

Design parts (📄) 
- ship the manifests and the argued tradeoff, clearly marked as not benchmarked. 

`terraform/` provisions the bare GPU node (g4dn.xlarge Spot, T4);
`ansible/` configures it (driver, CUDA, k3s). Both are ✅ validated
(`terraform fmt`/`validate` and `ansible-lint`'s production profile all pass),
but 📄 not applied/run: that costs real money and needs your AWS credentials,
so it waits for you to actually run it. Nothing here implies hardware it
didn't run on, in either direction — that's a choice, not a gap.
