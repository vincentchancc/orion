#!/usr/bin/env bash
set -euo pipefail

KUBECTL_BIN="${KUBECTL_BIN:-kubectl}"
TEST_NODE="${TEST_NODE:-}"
TEST_LABEL_KEY="${TEST_LABEL_KEY:-orion-test-non-gpu}"
TEST_LABEL_VAL="${TEST_LABEL_VAL:-true}"
TEST_POD="${TEST_POD:-gpu-filter-step27-non-gpu}"
MANIFEST_PATH="${MANIFEST_PATH:-examples/gpu-forced-non-gpu-node.yaml}"
WAIT_SECONDS="${WAIT_SECONDS:-8}"

resolve_kubectl() {
  if command -v "${KUBECTL_BIN}" >/dev/null 2>&1; then
    return
  fi
  if [[ "${KUBECTL_BIN}" == "kubectl" && -x "/usr/local/bin/kubectl" ]]; then
    KUBECTL_BIN="/usr/local/bin/kubectl"
    return
  fi
  echo "ERROR: kubectl not found. Set KUBECTL_BIN or install kubectl." >&2
  exit 1
}

patch_node_gpu() {
  local node="$1"
  local cap="$2"
  local alloc="$3"
  local patch_payload

  patch_payload="{\"status\":{\"capacity\":{\"nvidia.com/gpu\":\"${cap}\"},\"allocatable\":{\"nvidia.com/gpu\":\"${alloc}\"}}}"
  if "${KUBECTL_BIN}" patch --help 2>/dev/null | grep -q -- "--subresource"; then
    "${KUBECTL_BIN}" patch node "${node}" --subresource=status --type=merge -p "${patch_payload}" >/dev/null
    return
  fi

  if ! command -v jq >/dev/null 2>&1; then
    echo "ERROR: jq is required for kubectl versions without patch --subresource." >&2
    exit 1
  fi
  "${KUBECTL_BIN}" get --raw "/api/v1/nodes/${node}/status" \
    | jq --arg cap "${cap}" --arg alloc "${alloc}" \
      '.status.capacity["nvidia.com/gpu"]=$cap | .status.allocatable["nvidia.com/gpu"]=$alloc' \
    | "${KUBECTL_BIN}" replace --raw "/api/v1/nodes/${node}/status" -f - >/dev/null
}

restore_label() {
  local node="$1"
  local key="$2"
  local val="$3"
  if [[ -n "${val}" ]]; then
    "${KUBECTL_BIN}" label node "${node}" "${key}=${val}" --overwrite >/dev/null
  else
    "${KUBECTL_BIN}" label node "${node}" "${key}-" >/dev/null || true
  fi
}

cleanup() {
  local rc=$?
  set +e
  if [[ -n "${TEST_NODE}" && -n "${ORIG_GPU_CAP:-}" && -n "${ORIG_GPU_ALLOC:-}" ]]; then
    patch_node_gpu "${TEST_NODE}" "${ORIG_GPU_CAP}" "${ORIG_GPU_ALLOC}" >/dev/null
  fi
  if [[ -n "${TEST_NODE}" && -n "${ORIG_LABEL_VAL:-}" ]]; then
    restore_label "${TEST_NODE}" "${TEST_LABEL_KEY}" "${ORIG_LABEL_VAL}" >/dev/null
  fi
  "${KUBECTL_BIN}" -n default delete pod "${TEST_POD}" --ignore-not-found=true >/dev/null
  if [[ ${rc} -eq 0 ]]; then
    echo "Cleanup complete: restored node state and removed test pod."
  else
    echo "Cleanup complete after failure. Exit code: ${rc}" >&2
  fi
  exit ${rc}
}

resolve_kubectl

if [[ ! -f "${MANIFEST_PATH}" ]]; then
  echo "ERROR: manifest not found: ${MANIFEST_PATH}" >&2
  exit 1
fi

if [[ -z "${TEST_NODE}" ]]; then
  TEST_NODE="$("${KUBECTL_BIN}" get nodes -l '!node-role.kubernetes.io/control-plane' -o jsonpath='{.items[0].metadata.name}')"
fi
if [[ -z "${TEST_NODE}" ]]; then
  TEST_NODE="$("${KUBECTL_BIN}" get nodes -o jsonpath='{.items[0].metadata.name}')"
fi
if [[ -z "${TEST_NODE}" ]]; then
  echo "ERROR: no nodes found in current Kubernetes context." >&2
  exit 1
fi

if ! command -v jq >/dev/null 2>&1; then
  echo "ERROR: jq is required for this validation script." >&2
  exit 1
fi

ORIG_GPU_CAP="$("${KUBECTL_BIN}" get node "${TEST_NODE}" -o jsonpath='{.status.capacity.nvidia\.com/gpu}')"
ORIG_GPU_ALLOC="$("${KUBECTL_BIN}" get node "${TEST_NODE}" -o jsonpath='{.status.allocatable.nvidia\.com/gpu}')"
if [[ -z "${ORIG_GPU_CAP}" || -z "${ORIG_GPU_ALLOC}" ]]; then
  echo "ERROR: node ${TEST_NODE} does not have simulated nvidia.com/gpu values. Run step 25 first." >&2
  exit 1
fi

ORIG_LABEL_VAL="$("${KUBECTL_BIN}" get node "${TEST_NODE}" -o json | jq -r --arg k "${TEST_LABEL_KEY}" '.metadata.labels[$k] // ""')"

trap cleanup EXIT

"${KUBECTL_BIN}" -n default delete pod "${TEST_POD}" --ignore-not-found=true >/dev/null
"${KUBECTL_BIN}" label node "${TEST_NODE}" "${TEST_LABEL_KEY}=${TEST_LABEL_VAL}" --overwrite >/dev/null
patch_node_gpu "${TEST_NODE}" "0" "0"

echo "Test node configured as non-GPU: ${TEST_NODE}"
"${KUBECTL_BIN}" get node "${TEST_NODE}" -o jsonpath='{.metadata.name}{"\tcap="}{.status.capacity.nvidia\.com/gpu}{"\talloc="}{.status.allocatable.nvidia\.com/gpu}{"\n"}'

"${KUBECTL_BIN}" apply -f "${MANIFEST_PATH}" >/dev/null
sleep "${WAIT_SECONDS}"

phase="$("${KUBECTL_BIN}" -n default get pod "${TEST_POD}" -o jsonpath='{.status.phase}')"
node_name="$("${KUBECTL_BIN}" -n default get pod "${TEST_POD}" -o jsonpath='{.spec.nodeName}')"
events="$("${KUBECTL_BIN}" -n default get events --field-selector "involvedObject.kind=Pod,involvedObject.name=${TEST_POD}" --sort-by=.lastTimestamp -o custom-columns='LAST:.lastTimestamp,TYPE:.type,REASON:.reason,MESSAGE:.message')"

echo "Pod status: ${TEST_POD} phase=${phase} node=${node_name:-<none>}"
echo "Events:"
echo "${events}"

if [[ "${phase}" != "Pending" ]]; then
  echo "FAIL: expected Pending pod for filter rejection, got phase=${phase}" >&2
  exit 1
fi
if ! echo "${events}" | grep -q "Insufficient nvidia.com/gpu"; then
  echo "FAIL: expected FailedScheduling reason with Insufficient nvidia.com/gpu" >&2
  exit 1
fi

echo "PASS: step 27 filter validation succeeded."
