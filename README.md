# Orion

Orion is a Kubernetes-based GPU scheduling experimentation platform for AI workloads.

Instead of building a standalone cluster simulator, Orion runs on top of a lightweight Kubernetes cluster ("mini-kube") and extends the Kubernetes scheduler framework to experiment with GPU-aware scheduling policies.

The goal of Orion is to explore and prototype scheduling strategies used in modern AI infrastructure systems.

---

# Motivation

GPU clusters powering AI workloads often suffer from poor utilization due to:

- GPU fragmentation
- suboptimal scheduling policies
- unfair resource allocation
- inefficient batch workload placement

Orion allows engineers to experiment with new scheduling strategies directly within Kubernetes.

Topics explored include:

- GPU resource fragmentation
- bin packing strategies
- fairness policies
- batch scheduling
- cluster utilization
- ML workload orchestration

---

# Architecture

Orion builds on top of Kubernetes rather than reimplementing cluster infrastructure.

Kubernetes Cluster (mini-kube)
        │
        ▼
Orion Scheduler Plugin
        │
        ▼
Scheduling Policies
        │
        ▼
Metrics + Experiments

The system leverages Kubernetes primitives including:

- Pods
- Nodes
- scheduler framework plugins
- extended resources (GPUs)

This allows Orion to focus purely on **scheduling experimentation**.

---

# Development Environment

Orion runs on a lightweight Kubernetes cluster for development.

Recommended options:

- kind
- k3s
- minikube

Example setup:

kind cluster
3 nodes
simulated GPU resources

GPU resources may initially be simulated using Kubernetes extended resources.

Example:

resources:
  limits:
    nvidia.com/gpu: 2

---

# Version Roadmap

## V1 — Custom Scheduler Plugin

- run Orion on mini-kube
- implement Kubernetes scheduler plugin
- GPU-aware filtering
- basic node scoring

V1 non-goals:

- no standalone scheduler implementation
- no cluster state reimplementation outside Kubernetes API objects
- no simulator-only scheduling path for core plugin behavior

V1 local target:

- minikube profile `orion-multi`
- 3-node cluster using Docker driver

---

## V2 — GPU Scheduling Policies

Add:

- GPU bin packing
- pack vs spread scheduling
- fragmentation metrics

---

## V3 — Batch Scheduling

Add concepts inspired by Volcano:

- job queues
- priorities
- preemption
- gang scheduling

---

## V4 — Agent Integration

Introduce automation agents that:

- submit workloads
- monitor cluster state
- run scheduling experiments

---

## V5 — Volcano Integration + Stress Comparison

- install Volcano plugin alongside Orion scheduler
- create stress tests comparing Orion custom scheduler vs Volcano

---

## V6 — Observability

Add observability stack and scheduler visibility:

- Prometheus metrics collection
- Grafana dashboards
- Kubernetes-emitted metrics integration (scheduler, nodes, pods)

---

## V7 — Finance Workloads

Simulate workloads such as:

- portfolio backtesting
- factor model training
- Monte Carlo simulations

These workloads stress test scheduling policies.


---

# Learning Goals

Orion is designed to help engineers understand:

- Kubernetes scheduler internals
- GPU workload scheduling
- batch orchestration
- ML infrastructure design
- cluster resource efficiency

---

# Project Structure

orion
│
├─ cmd/
│   └─ scheduler/
│
├─ internal/
│   ├─ scheduler/
│   ├─ policies/
│   ├─ workloads/
│   └─ metrics/
│
├─ deploy/
│
├─ design.md
├─ AGENTS.md
└─ README.md

---

# Running Orion

Start a multi-node minikube cluster (3 nodes):

minikube start -p orion-multi --nodes=3 --driver=docker

Verify cluster status:

minikube profile list
kubectl config current-context
kubectl get nodes -o wide
kubectl get pods -A

Stop, restart, or delete the cluster:

minikube stop -p orion-multi
minikube start -p orion-multi
minikube delete -p orion-multi

Use the helper script:

./scripts/run.sh start
./scripts/run.sh status
./scripts/run.sh stop

Verify simulated node GPU resources:

./scripts/verify-node-gpu.sh

Validate V1 filter and score behavior:

./scripts/validate-step27-filter.sh
./scripts/validate-step28-score.sh

Build the Orion scheduler:

go build ./cmd/scheduler

Build and deploy the custom scheduler to minikube:

./scripts/deploy-scheduler.sh

Optional deploy environment overrides:

- PROFILE (default: orion-multi)
- NODES (default: 3)
- DRIVER (default: docker)
- SIMULATE_GPU (default: true)
- GPU_CAPACITY (default: 2)
- GPU_ALLOCATABLE (default: GPU_CAPACITY)

Deployment assets:

- deploy/Dockerfile.scheduler
- deploy/config/orion-scheduler-config.yaml
- deploy/orion-scheduler.yaml
- scripts/deploy-scheduler.sh

Manual commands (equivalent):

mkdir -p bin
TARGET_ARCH="$(kubectl get nodes -o jsonpath='{.items[0].status.nodeInfo.architecture}')"
CGO_ENABLED=0 GOOS=linux GOARCH="${TARGET_ARCH}" go build -o bin/orion-scheduler ./cmd/scheduler
minikube -p orion-multi image build --all=true -t orion-scheduler:dev -f deploy/Dockerfile.scheduler .
kubectl apply -f deploy/config/orion-scheduler-config.yaml
kubectl apply -f deploy/orion-scheduler.yaml
kubectl -n kube-system rollout restart deployment/orion-scheduler
kubectl -n kube-system rollout status deployment/orion-scheduler

GPU workload examples:

kubectl apply -f examples/gpu-job.yaml
kubectl apply -f examples/gpu-pod.yaml
kubectl apply -f examples/gpu-too-big.yaml

---

# Scoring Strategy

The `OrionGPUAware` score plugin supports two GPU placement strategies:

- `pack` (default): prefer nodes with lower leftover GPU after placement
- `spread`: prefer nodes with higher leftover GPU after placement

Strategy is configured in:

- deploy/config/orion-scheduler-config.yaml

Example plugin config:

```yaml
pluginConfig:
  - name: OrionGPUAware
    args:
      scoringStrategy: pack
```

To switch to spread, set `scoringStrategy: spread` and redeploy:

```
kubectl apply -f deploy/config/orion-scheduler-config.yaml
kubectl -n kube-system rollout restart deployment/orion-scheduler
kubectl -n kube-system rollout status deployment/orion-scheduler
```
---

# Testing

Run all tests:

go test ./...

Run scheduler plugin tests only:

go test ./internal/scheduler/gpuaware -v

The GPU-aware test suite covers:

- Filter behavior for sufficient/insufficient GPU capacity
- Score behavior for non-GPU pods, missing node info, and raw leftover GPU scoring
- NormalizeScore behavior for both `pack` and `spread`

Run observability metric unit tests:

go test ./internal/metrics -v

---

# V1 Validation Flow

Recommended end-to-end V1 verification sequence:

```
./scripts/deploy-scheduler.sh
./scripts/verify-node-gpu.sh
./scripts/validate-step27-filter.sh
./scripts/validate-step28-score.sh
go test ./...
```

Acceptance criteria checklist:

- roadmap/v1_acceptance_criteria.md

---

# Observability

The `OrionGPUAware` plugin emits:

- Structured logs for plugin initialization, filter decisions, and score decisions
- Prometheus counter `orion_gpuaware_filter_evaluations_total`
- Prometheus counter `orion_gpuaware_score_evaluations_total`
- Prometheus counter `orion_gpuaware_normalize_score_calls_total`

Log check example:

kubectl -n kube-system logs deploy/orion-scheduler --tail=300 | rg "OrionGPUAware|Initialized Orion GPU-aware"

Note: kube-scheduler `/metrics` is secured by authn/authz. Use an authenticated in-cluster scraper (Prometheus) or Kubernetes API proxy with appropriate permissions.
