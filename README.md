# Glass House ☸️

> Glasshouse demonstrates how production LLM inference works on Kubernetes,
> separating the request-serving path from the control plane while clearly
> distinguishing which components are measured on real hardware (✅), which are
> simulated (🧪), and which are design proposals (📄).

See **[SPEC.md](SPEC.md)** for the versioned component/hardware matrix and
**[docs/architecture.md](docs/architecture.md)** for the hot-path / control-plane diagrams.

## The one decision that carries the repo

The Gateway does not round-robin. The GIE Endpoint Picker routes on KV-cache
prefix locality. The measured effect is in
**[experiments/prefix-routing/](experiments/prefix-routing/)** — run it with no GPU:

```bash
make experiment
```

## Layout

```
cmd/bff/                     OpenAI-compatible streaming BFF (Go)
experiments/prefix-routing/  ✅ TTFT harness: round-robin vs KV-aware (+ mock)
deploy/hotpath/              vLLM · InferencePool+EPP · Gateway · Redis KV indexer
deploy/controlplane/         Kueue · GPU time-slicing   (off the request path)
sim/kwok/                    🧪 control-plane scale simulation
```

## Run the full hot path (needs a GPU node)

```bash
make deploy-controlplane      # Kueue quota + GPU time-slicing
make deploy-hotpath           # vLLM + InferencePool + Gateway
# install the EPP via the IGW helm chart — see deploy/hotpath/20-inferencepool.yaml
```

## Run the control-plane scale sim (no GPU, no cloud spend)

```bash
make sim-up      # kwokctl cluster + 200 virtual GPU nodes
make sim-load     # schedule 500 GPU-requesting pods, report pods/s + apiserver RSS
make sim-down     # tear down
```

🧪 Modeled — see [sim/kwok/README.md](sim/kwok/README.md) for the caveat on what this number does and doesn't prove.

*© 2026 [Hitesh Kumar Sahu](https://hiteshsahu.com) · Apache 2.0*
