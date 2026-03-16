#!/usr/bin/env bash
set -euo pipefail

PROFILE="${PROFILE:-orion-multi}"
IMAGE="${IMAGE:-orion-scheduler:dev}"
NAMESPACE="${NAMESPACE:-kube-system}"
TARGET_ARCH="${TARGET_ARCH:-}"
NODES="${NODES:-3}"
DRIVER="${DRIVER:-docker}"
SIMULATE_GPU="${SIMULATE_GPU:-true}"
GPU_CAPACITY="${GPU_CAPACITY:-2}"
GPU_ALLOCATABLE="${GPU_ALLOCATABLE:-${GPU_CAPACITY}}"

echo "==> Ensuring minikube profile '${PROFILE}' is running"
if ! minikube -p "${PROFILE}" status >/dev/null 2>&1; then
  echo "==> Starting minikube profile '${PROFILE}' (nodes=${NODES}, driver=${DRIVER})"
  minikube start -p "${PROFILE}" --nodes="${NODES}" --driver="${DRIVER}"
fi

# Prefer cluster node architecture; fallback to local machine if cluster is unavailable.
if [[ -z "${TARGET_ARCH}" ]]; then
  TARGET_ARCH="$(kubectl get nodes -o jsonpath='{.items[0].status.nodeInfo.architecture}' 2>/dev/null || true)"
fi

if [[ -z "${TARGET_ARCH}" ]]; then
  case "$(uname -m)" in
    arm64|aarch64) TARGET_ARCH="arm64" ;;
    x86_64|amd64) TARGET_ARCH="amd64" ;;
    *) TARGET_ARCH="amd64" ;;
  esac
fi

# patch_node_gpu simulates GPU resources on a node status object.
# kubectl v1.21 doesn't support patch --subresource=status, so we fallback
# to updating /status directly via the API using jq + replace --raw.
patch_node_gpu() {
  local node="$1"
  local patch_payload
  patch_payload="{\"status\":{\"capacity\":{\"nvidia.com/gpu\":\"${GPU_CAPACITY}\"},\"allocatable\":{\"nvidia.com/gpu\":\"${GPU_ALLOCATABLE}\"}}}"

  if kubectl patch --help 2>/dev/null | grep -q -- "--subresource"; then
    kubectl patch node "${node}" --subresource=status --type=merge -p "${patch_payload}" >/dev/null
    return
  fi

  if ! command -v jq >/dev/null 2>&1; then
    echo "ERROR: jq is required to patch node status with this kubectl version." >&2
    exit 1
  fi

  kubectl get --raw "/api/v1/nodes/${node}/status" \
    | jq --arg cap "${GPU_CAPACITY}" --arg alloc "${GPU_ALLOCATABLE}" \
      '.status.capacity["nvidia.com/gpu"]=$cap | .status.allocatable["nvidia.com/gpu"]=$alloc' \
    | kubectl replace --raw "/api/v1/nodes/${node}/status" -f - >/dev/null
}

# Optionally patch nodes to simulate GPU extended resources for local experiments.
if [[ "${SIMULATE_GPU}" == "true" ]]; then
  echo "==> Simulating GPU resources on nodes (capacity=${GPU_CAPACITY}, allocatable=${GPU_ALLOCATABLE})"
  for node in $(kubectl get nodes -o jsonpath='{range .items[*]}{.metadata.name}{" "}{end}'); do
    patch_node_gpu "${node}"
  done
  echo -e "NAME\tCAP_GPU\tALLOC_GPU"
  kubectl get nodes -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.status.capacity.nvidia\.com/gpu}{"\t"}{.status.allocatable.nvidia\.com/gpu}{"\n"}{end}'
fi

# Build a Linux scheduler binary that matches minikube node architecture.
echo "==> Building scheduler binary for linux/${TARGET_ARCH}"
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH="${TARGET_ARCH}" go build -o bin/orion-scheduler ./cmd/scheduler

# Build image directly inside minikube and copy it to all nodes (multi-node safe).
echo "==> Building image ${IMAGE} inside minikube (${PROFILE}) on all nodes"
minikube -p "${PROFILE}" image build --all=true -t "${IMAGE}" -f deploy/Dockerfile.scheduler .

# Apply manifests and force a rollout so the deployment picks up the latest local image.
echo "==> Applying scheduler manifests"
kubectl apply -f deploy/config/orion-scheduler-config.yaml
kubectl apply -f deploy/orion-scheduler.yaml

echo "==> Restarting deployment to pick up latest image"
kubectl -n "${NAMESPACE}" rollout restart deployment/orion-scheduler
kubectl -n "${NAMESPACE}" rollout status deployment/orion-scheduler

echo "==> Done"
kubectl -n "${NAMESPACE}" get pods -l app=orion-scheduler -o wide
