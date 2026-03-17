#!/usr/bin/env bash
set -euo pipefail

GPU_CAPACITY="${GPU_CAPACITY:-2}"
GPU_ALLOCATABLE="${GPU_ALLOCATABLE:-${GPU_CAPACITY}}"
KUBECTL_BIN="${KUBECTL_BIN:-kubectl}"

if ! command -v "${KUBECTL_BIN}" >/dev/null 2>&1; then
  if [[ "${KUBECTL_BIN}" == "kubectl" && -x "/usr/local/bin/kubectl" ]]; then
    KUBECTL_BIN="/usr/local/bin/kubectl"
  else
    echo "ERROR: kubectl not found. Set KUBECTL_BIN or install kubectl." >&2
    exit 1
  fi
fi

nodes="$("${KUBECTL_BIN}" get nodes -o jsonpath='{range .items[*]}{.metadata.name}{" "}{end}')"
if [[ -z "${nodes// }" ]]; then
  echo "ERROR: no nodes found in current Kubernetes context." >&2
  exit 1
fi

echo "Checking node GPU resources (expected capacity=${GPU_CAPACITY}, allocatable=${GPU_ALLOCATABLE})"
echo -e "NAME\tCAP_GPU\tALLOC_GPU"

all_ok=true
for node in ${nodes}; do
  cap="$("${KUBECTL_BIN}" get node "${node}" -o jsonpath='{.status.capacity.nvidia\.com/gpu}')"
  alloc="$("${KUBECTL_BIN}" get node "${node}" -o jsonpath='{.status.allocatable.nvidia\.com/gpu}')"

  cap="${cap:-<none>}"
  alloc="${alloc:-<none>}"
  echo -e "${node}\t${cap}\t${alloc}"

  if [[ "${cap}" != "${GPU_CAPACITY}" || "${alloc}" != "${GPU_ALLOCATABLE}" ]]; then
    all_ok=false
  fi
done

if [[ "${all_ok}" != "true" ]]; then
  echo "FAIL: one or more nodes do not match expected GPU values." >&2
  exit 1
fi

echo "PASS: all nodes match expected GPU values."
