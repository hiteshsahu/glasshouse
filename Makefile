.PHONY: build vet experiment bff docs clean deploy-hotpath deploy-controlplane deploy-observability sim-up sim-load sim-down print-cluster

# Single source of truth for the sim's cluster name, GPU product, and GPU
# counts — the go script queries print-cluster instead of hardcoding a second
# default, so there's exactly one place to change these.
KWOK_CLUSTER ?= glasshouse-sim
KWOK_GPU_PRODUCT ?= NVIDIA-T4
KWOK_NODES ?= 200
KWOK_GPUS_PER_NODE ?= 8
KWOK_PODS ?= 500
KWOK_GPUS_PER_POD ?= 1
KWOK_KUBECONFIG ?= /tmp/$(KWOK_CLUSTER).kubeconfig

# Must match ansible/group_vars/gpu_nodes.yml's nvidia_device_plugin_version —
# that's what installs the nvdp release this target points at a time-slicing config.
NVDP_VERSION ?= 0.19.3

print-cluster:
	@echo $(KWOK_CLUSTER)

build:
	go build ./...

vet:
	go vet ./...

# Run the prefix-routing experiment locally against two mock replicas (no GPU).
experiment:
	@echo ">> starting two mock replicas (cache-cap 18)"
	@go build -o /tmp/gh-mock ./experiments/prefix-routing/mockserver
	@/tmp/gh-mock -addr :18001 -name replica-a -cache-cap 18 & echo $$! > /tmp/gh-a.pid
	@/tmp/gh-mock -addr :18002 -name replica-b -cache-cap 18 & echo $$! > /tmp/gh-b.pid
	@sleep 1
	@go run ./experiments/prefix-routing -mode local -n 600 -sessions 48; \
	  kill `cat /tmp/gh-a.pid` `cat /tmp/gh-b.pid` 2>/dev/null || true

bff:
	GLASSHOUSE_ADDR=:8080 go run ./backend/bff

# Regenerate backend/bff/docs/{swagger.json,swagger.yaml} from the @-annotations
# in backend/bff/main.go. Run after changing a route or its annotations — the
# spec is generated, not hand-maintained. Requires: go install github.com/swaggo/swag/cmd/swag@latest
docs:
	swag init -d backend/bff -g main.go -o backend/bff/docs --outputTypes json,yaml -q

deploy-controlplane:
	kubectl apply -f kubernetes/controlplane/kueue.yaml
	kubectl apply -f kubernetes/controlplane/gpu-timeslicing.yaml
	helm repo add nvdp https://nvidia.github.io/k8s-device-plugin
	helm upgrade nvdp nvdp/nvidia-device-plugin \
	  --version $(NVDP_VERSION) --namespace kube-system --reuse-values \
	  --set config.name=time-slicing-config --set config.default=t4

deploy-hotpath:
	kubectl apply -f kubernetes/hotpath/

# Order matters: the namespace, then kube-prometheus-stack (registers the
# ServiceMonitor CRD), then dcgm-exporter and the vLLM ServiceMonitor which
# both depend on that CRD existing. See kubernetes/observability/README.md.
deploy-observability:
	kubectl apply -f kubernetes/observability/00-namespace.yaml
	helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
	helm repo add gpu-helm-charts https://nvidia.github.io/dcgm-exporter/helm-charts
	helm repo update
	helm install prometheus prometheus-community/kube-prometheus-stack \
	  --namespace monitoring --version 58.7.2 \
	  -f kubernetes/observability/prometheus/values.yaml --wait --timeout=10m
	helm install dcgm-exporter gpu-helm-charts/dcgm-exporter \
	  --namespace monitoring --version 4.8.2 \
	  -f kubernetes/observability/dcgm-exporter/values.yaml --wait
	kubectl apply -f kubernetes/observability/vllm-servicemonitor.yaml
	kubectl create configmap glasshouse-inference-dashboard -n monitoring \
	  --from-file=glasshouse-inference.json=kubernetes/observability/grafana/dashboards/glasshouse-inference.json \
	  --dry-run=client -o yaml | kubectl label -f - --local -o yaml grafana_dashboard=1 | kubectl apply -f -

# 🧪 KWOK control-plane scale sim (no GPU, no cloud spend). See infra/sim/kwok/README.md.
sim-up:
	kwokctl create cluster --name $(KWOK_CLUSTER) --runtime binary
	kwokctl --name $(KWOK_CLUSTER) get kubeconfig > $(KWOK_KUBECONFIG)
	KUBECONFIG=$(KWOK_KUBECONFIG) ./infra/sim/kwok/gen-nodes.sh $(KWOK_NODES) $(KWOK_GPUS_PER_NODE) $(KWOK_GPU_PRODUCT) | \
	  KUBECONFIG=$(KWOK_KUBECONFIG) kubectl apply -f -

sim-load:
	KUBECONFIG=$(KWOK_KUBECONFIG) ./infra/sim/kwok/measure.sh $(KWOK_PODS) $(KWOK_GPUS_PER_POD) $(KWOK_CLUSTER)

sim-down:
	kwokctl delete cluster --name $(KWOK_CLUSTER)
	rm -f $(KWOK_KUBECONFIG)

clean:
	rm -f /tmp/gh-mock /tmp/gh-*.pid
