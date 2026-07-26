.PHONY: build vet experiment bff clean deploy-hotpath deploy-controlplane sim-up sim-load sim-down

KWOK_CLUSTER ?= glasshouse-sim
KWOK_NODES ?= 200
KWOK_GPUS_PER_NODE ?= 8
KWOK_PODS ?= 500
KWOK_KUBECONFIG ?= /tmp/$(KWOK_CLUSTER).kubeconfig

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
	GLASSHOUSE_ADDR=:8080 go run ./cmd/bff

deploy-controlplane:
	kubectl apply -f deploy/controlplane/kueue.yaml
	kubectl apply -f deploy/controlplane/gpu-timeslicing.yaml

deploy-hotpath:
	kubectl apply -f deploy/hotpath/


# 🧪 KWOK control-plane scale sim (no GPU, no cloud spend). See sim/kwok/README.md.
sim-up:
	kwokctl create cluster --name $(KWOK_CLUSTER) --runtime binary
	kwokctl --name $(KWOK_CLUSTER) get kubeconfig > $(KWOK_KUBECONFIG)
	KUBECONFIG=$(KWOK_KUBECONFIG) ./sim/kwok/gen-nodes.sh $(KWOK_NODES) $(KWOK_GPUS_PER_NODE) | \
	  KUBECONFIG=$(KWOK_KUBECONFIG) kubectl apply -f -

sim-load:
	KUBECONFIG=$(KWOK_KUBECONFIG) ./sim/kwok/measure.sh $(KWOK_PODS) $(KWOK_CLUSTER)

sim-down:
	kwokctl delete cluster --name $(KWOK_CLUSTER)
	rm -f $(KWOK_KUBECONFIG)

clean:
	rm -f /tmp/gh-mock /tmp/gh-*.pid
