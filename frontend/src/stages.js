import MonitorIcon from "@mui/icons-material/Monitor";
import DnsIcon from "@mui/icons-material/Dns";
import HubIcon from "@mui/icons-material/Hub";
import CallSplitIcon from "@mui/icons-material/CallSplit";
import ViewModuleIcon from "@mui/icons-material/ViewModule";
import MemoryIcon from "@mui/icons-material/Memory";
import StorageIcon from "@mui/icons-material/Storage";
import ScheduleIcon from "@mui/icons-material/Schedule";
import LayersIcon from "@mui/icons-material/Layers";
import SpeedIcon from "@mui/icons-material/Speed";

// Per-request hot path, in order. `dyn` produces a live annotation from metrics.
export const HOT_PATH = [
  { id: "ui", label: "React UI", sub: "Material UI · SSE client", icon: MonitorIcon,
    detail: "Prompt captured; opens a streaming connection and renders tokens as they arrive." },
  { id: "bff", label: "Chat BFF", sub: "auth · history · templating", icon: DnsIcon,
    detail: "Assembles history, applies the template, forms an OpenAI-compatible request, streams SSE back." },
  { id: "gw", label: "Envoy Gateway", sub: "Gateway API · L7", icon: HubIcon,
    detail: "L7 ingress; delegates the routing decision to the EPP via ext-proc instead of round-robin." },
  { id: "gaie", label: "GAIE Endpoint Picker", sub: "InferencePool · EPP", icon: CallSplitIcon,
    detail: "Scores replicas on KV-cache prefix match, queue depth and KV utilization, then picks the best endpoint.",
    dyn: (m) => `picked ${m.replica} · prefix HIT ${m.kvHit}% · queue ${m.queue}` },
  { id: "serve", label: "Serving replica", sub: "KServe · llm-d", icon: ViewModuleIcon,
    detail: "KServe owns lifecycle & autoscaling; llm-d runs distributed serving on vLLM.",
    dyn: () => "prefill computes prompt KV → decode worker" },
  { id: "engine", label: "Inference engine", sub: "vLLM ·or· TensorRT-LLM", icon: MemoryIcon,
    detail: "Paged attention + in-flight batching. Autoregressive decode emits tokens.",
    dyn: (m) => `in-flight batch: ${m.batch} · decoding…` },
  { id: "gpu", label: "GPU · KV cache (HBM)", sub: "paged blocks · time-slice", icon: StorageIcon,
    detail: "KV cache in HBM as paged blocks; replica holds a full GPU or a time-sliced share.",
    dyn: (m) => `${m.tps} tok/s` },
];

export const CONTROL_PLANE = [
  { id: "kueue", label: "Kueue", sub: "quota · gang · fair-share", icon: ScheduleIcon,
    note: "Admits serving Deployments & batch Jobs against ClusterQueue quotas. Gates pods getting GPUs — never routes a request." },
  { id: "share", label: "GPU sharing", sub: "time-slice · MIG · DRA", icon: LayersIcon,
    note: "GPU Operator + DRA carve the physical GPU into shareable slices that pods land on." },
  { id: "ctl", label: "KServe controller", sub: "autoscale · scale-to-zero", icon: SpeedIcon,
    note: "Reacts to queue depth / KV utilization to add or remove replicas — changing the pool the EPP routes over." },
];
