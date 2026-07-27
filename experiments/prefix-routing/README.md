# Experiment: prefix-cache-aware routing

The one decision Glasshouse is built around: routing a shared-prefix workload to
the replica that already holds the prefix (what the GIE Endpoint Picker does)
versus spraying it round-robin. Same engine, same prompts — only routing changes.

## Hypothesis

When many conversations share long prefixes and each replica's KV cache is
finite, round-robin scatters every conversation across the whole pool, so each
replica must cache every prefix and thrashes under capacity pressure. Prefix-aware
routing keeps each conversation on one replica, so caches stay warm and TTFT drops.

## Method

- N requests over `sessions` distinct conversation prefixes, random arrival order
  (uncorrelated with the round-robin index — as real traffic is).
- Two replicas, each with a finite prefix cache (`-cache-cap`, an LRU standing in
  for finite KV cache in HBM).
- **Baseline:** route by request index (`i % replicas`).
- **KV-aware:** route each session to its owner replica (`session % replicas`) —
  the locality the EPP's prefix-cache scorer produces.
- Metric: TTFT (time to first content token) over an identical arrival sequence.

## Run it (local, no GPU)

```bash
make experiment          # builds, starts two mock replicas, runs both strategies
# or manually:
go run ./experiments/prefix-routing/mockserver -addr :18001 -name a -cache-cap 18 &
go run ./experiments/prefix-routing/mockserver -addr :18002 -name b -cache-cap 18 &
go run ./experiments/prefix-routing -mode local -n 600 -sessions 48
```

## Sample result — 🧪 mock, mechanism only

Two replicas, 48 sessions, per-replica cache capacity 18, 600 requests:

```
round-robin (baseline)   mean=42.7ms  p50=54.9ms  p90=55.7ms  p99=55.9ms  n=600
kv-cache-aware (EPP)     mean=27.5ms  p50=16.3ms  p90=55.3ms  p99=55.6ms  n=600

TTFT mean improvement: 42.7ms -> 27.5ms  (36% lower)
```

Read it honestly: KV-aware routing moves the **median from a cache miss to a hit**
and cuts **mean TTFT ~36%**. The **p99 tail stays similar** — KV-aware still pays
warmup misses, and here its owned subset (24) slightly exceeds cache (18), so some
eviction remains. It shifts the distribution; it is not a magic fix.

**These magnitudes are from the mock**, which only models prefill-on-miss vs
prefill-on-hit. They demonstrate the *mechanism and the harness*, not vLLM
numbers. Real magnitudes depend on model, prompt length, and HBM — measure them
in `gateway` mode.

## Run it for real (✅, needs the cluster)

1. Deploy two vLLM replicas with `--enable-prefix-caching` and the InferencePool
   + EPP (`infra/deploy/hotpath/`).
2. Baseline: point `--gateway` at a plain round-robin `Service` over the replicas.
3. KV-aware: point `--gateway` at the Inference Gateway (EPP-backed).

```bash
go run ./experiments/prefix-routing -mode gateway --gateway http://<svc>   # baseline
go run ./experiments/prefix-routing -mode gateway --gateway http://<igw>   # kv-aware
```

Record both, label them ✅, and drop the TTFT chart in `docs/`.
