.PHONY: build vet experiment bff docs clean deploy-hotpath deploy-controlplane sim-up sim-load sim-down print-cluster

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
	kubectl apply -f infra/deploy/controlplane/kueue.yaml
	kubectl apply -f infra/deploy/controlplane/gpu-timeslicing.yaml

deploy-hotpath:
	kubectl apply -f infra/deploy/hotpath/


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
