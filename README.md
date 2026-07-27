# Glass House ☸️

> Glasshouse demonstrates how production LLM inference works on Kubernetes,
> separating the request-serving path from the control plane while clearly
> distinguishing which components are measured on real hardware (✅), which are
> simulated (🧪), and which are design proposals (📄).

See **[docs/SPEC.md](docs/SPEC.md)** for the versioned component/hardware matrix and
**[docs/architecture.md](docs/architecture.md)** for the hot-path / control-plane diagrams.

## ⚡ Quickstart

### ⚙️ Install dependencies

```bash
# go mod download + npm install (frontend skipped, doesn't exist yet)
./go setup                     

# sanity-check go/kubectl/kwokctl are present
./go check_tools               
```

check_tools will check: 
- Go 1.22+ (backend), 
- `kubectl`: control-plane real
- `kwokctl`: control plane simulation
-  Node/npm (frontend — not yet in the repo).

### ▶️ Run

### Start Backend
Start Go backend bff

```bash

# Start BFF on :8080 — proxies /v1/chat/completions to the gateway
./go backend    # or: make bff
```
- BFF Backend start at: http://localhost:8080

### API docs 
Docs are generated from `@`-annotations in `backend/bff/main.go`:

```bash
./go docs_backend    # build latest docs
```
- API Docs hosted at: http://localhost:8080/docs 

### Start Frontend
```bash
# Vite dev server on :5173, proxies to the BFF (once frontend/ exists)
./go frontend   
```

---

## 🔎 Test

```bash
make experiment   # prefix-cache routing harness — no GPU, no cluster, ~30s
go vet ./...
```

### 🧪 Control Plane Stress Test
Uses kwok simulation: no GPU, no cloud spend

```bash
./go nodes 200                 # spins up a real kube-scheduler/apiserver + 200 fake GPU nodes
./go load 500 1                # schedules 500 pods requesting 1 GPU each, reports pods/s + apiserver RSS
./go nodes clean                # tears the whole thing down

```

## How it works

Two planes, kept deliberately separate. The **hot path** (solid arrows) serves
one request. The **control plane** (dashed arrows) decides, ahead of any
request, whether a pod gets a GPU at all — it never routes traffic itself.
Full breakdown, per-component evidence tiers, and two more detailed diagrams:
[docs/architecture.md](docs/architecture.md).

```mermaid
flowchart TD
    UI["React UI<br/>📄 design"] --> BFF["Chat BFF (Go)<br/>✅"]
    BFF --> GW["Envoy Gateway<br/>✅"]
    GW --> EPP["GIE Endpoint Picker<br/>✅<br/>scores: KV-prefix · queue depth · KV util"]
    KV[("Redis<br/>KV-cache indexer<br/>✅")] -.-> EPP
    EPP --> R1["vLLM replica A<br/>✅"]
    EPP --> R2["vLLM replica B<br/>✅"]
    R1 --> GPU[("GPU HBM<br/>paged KV cache<br/>✅")]
    R2 --> GPU

    CQ["Kueue<br/>ClusterQueue quota<br/>✅"] -.admits.-> R1
    CQ -.admits.-> R2
    OP["GPU Operator<br/>time-slicing · ✅"] -.enables.-> GPU
    HPA["Autoscaler<br/>✅<br/>KV-util / queue depth,<br/>never CPU"] -.scales.-> R1
    HPA -.scales.-> R2

    linkStyle 0,1,2,4,5,6,7 stroke:#4a9,stroke-width:2px
    linkStyle 3,8,9,10,11 stroke:#999,stroke-width:1px,stroke-dasharray: 4 3
```

**Why it's not round-robin.** The Gateway hands endpoint selection to the EPP,
which routes each request to the replica that already holds its prompt's
KV-cache prefix — skipping recompute (prefill) on the shared segment. Kueue,
GPU time-slicing, and autoscaling sit entirely off that path: they decide
*whether a replica exists and holds a GPU*, never *which replica serves this
request*. Conflating the two is the most common mistake in stacks like this.

## The one decision that carries the repo

The Gateway does not round-robin. The GIE Endpoint Picker routes on KV-cache
prefix locality. The measured effect is in
**[experiments/prefix-routing/](experiments/prefix-routing/)** — run it with no GPU:

```bash
make experiment
```

## 📁 Project Structure

```
.
│
├── backend/
│   └── bff/              # OpenAI-compatible streaming BFF (Go) — cmd/bff
│
├── frontend/             # React UI (not yet in the repo — see Quickstart)
│
├── experiments/
│   └── prefix-routing/   # ✅ TTFT harness: round-robin vs KV-aware (+ mock replicas)
│
├── infra/
│   ├── deploy/
│   │   ├── hotpath/      # vLLM · InferencePool+EPP · Gateway · Redis KV indexer
│   │   ├── controlplane/ # Kueue · GPU time-slicing        (off the request path)
│   │   └── observability/# DCGM → Prometheus → Grafana                 (planned)
│   └── sim/
│       └── kwok/         # 🧪 control-plane scale sim — gen-nodes/workload, measure.sh, CL2 config
│
├── docs/
│   ├── architecture.md   # hot-path / control-plane diagrams
│   └── SPEC.md           # versioned component/hardware matrix, evidence tiers
│
├── go                    # whole-app dev helper (backend + frontend + sim)
├── Makefile              # build, vet, experiment, bff, deploy-*, sim-*
├── go.mod
├── README.md
└── LICENSE
```

## Run the full hot path (needs a GPU node)

```bash
make deploy-controlplane      # Kueue quota + GPU time-slicing
make deploy-hotpath           # vLLM + InferencePool + Gateway
# install the EPP via the IGW helm chart — see infra/deploy/hotpath/20-inferencepool.yaml
```



🧪 Modeled — see [infra/sim/kwok/README.md](infra/sim/kwok/README.md) for the caveat on what this number does and doesn't prove.

*© 2026 [Hitesh Kumar Sahu](https://hiteshsahu.com) · Apache 2.0*
