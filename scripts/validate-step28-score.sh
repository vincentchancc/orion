#!/usr/bin/env bash
set -euo pipefail

KUBECTL_BIN="${KUBECTL_BIN:-kubectl}"
NAMESPACE="${NAMESPACE:-default}"
SCHEDULER_NAMESPACE="${SCHEDULER_NAMESPACE:-kube-system}"
SCHEDULER_CONFIGMAP="${SCHEDULER_CONFIGMAP:-orion-scheduler-config}"
SCHEDULER_NAME="${SCHEDULER_NAME:-orion-scheduler-pack}"
SCORING_STRATEGY="${SCORING_STRATEGY:-}"

CANDIDATE_LABEL_KEY="${CANDIDATE_LABEL_KEY:-orion-test-score-candidate}"
PACK_TARGET_LABEL_KEY="${PACK_TARGET_LABEL_KEY:-orion-test-score-pack-target}"

OCCUPIER_POD="${OCCUPIER_POD:-gpu-score-step28-occupier}"
PROBE_POD="${PROBE_POD:-gpu-score-step28-probe}"
WAIT_TIMEOUT_SECONDS="${WAIT_TIMEOUT_SECONDS:-90}"

NODE_A="${NODE_A:-}"
NODE_B="${NODE_B:-}"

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

resolve_strategy() {
  if [[ -n "${SCORING_STRATEGY}" ]]; then
    echo "${SCORING_STRATEGY}"
    return
  fi

  local config_yaml strategy
  config_yaml="$("${KUBECTL_BIN}" -n "${SCHEDULER_NAMESPACE}" get configmap "${SCHEDULER_CONFIGMAP}" -o jsonpath='{.data.config\.yaml}')"
  strategy="$(printf '%s\n' "${config_yaml}" | awk -v scheduler="${SCHEDULER_NAME}" '
    $1 == "-" && $2 == "schedulerName:" {
      in_profile = ($3 == scheduler)
      next
    }
    in_profile && $1 == "scoringStrategy:" {
      print tolower($2)
      exit
    }
  ')"

  if [[ -n "${strategy}" ]]; then
    echo "${strategy}"
    return
  fi

  case "${SCHEDULER_NAME}" in
    *spread) echo "spread" ;;
    *) echo "pack" ;;
  esac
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

wait_for_pod_assignment() {
  local pod="$1"
  local timeout="$2"

  for ((i=0; i<timeout; i++)); do
    local node_name phase
    node_name="$("${KUBECTL_BIN}" -n "${NAMESPACE}" get pod "${pod}" -o jsonpath='{.spec.nodeName}' 2>/dev/null || true)"
    phase="$("${KUBECTL_BIN}" -n "${NAMESPACE}" get pod "${pod}" -o jsonpath='{.status.phase}' 2>/dev/null || true)"

    if [[ -n "${node_name}" ]]; then
      echo "${node_name}"
      return 0
    fi
    if [[ "${phase}" == "Failed" ]]; then
      echo "ERROR: pod ${pod} failed before scheduling." >&2
      return 1
    fi
    sleep 1
  done

  echo "ERROR: timeout waiting for pod ${pod} assignment (${timeout}s)." >&2
  return 1
}

cleanup() {
  local rc=$?
  set +e
  "${KUBECTL_BIN}" -n "${NAMESPACE}" delete pod "${OCCUPIER_POD}" --ignore-not-found=true >/dev/null
  "${KUBECTL_BIN}" -n "${NAMESPACE}" delete pod "${PROBE_POD}" --ignore-not-found=true >/dev/null

  if [[ -n "${SELECTED_NODE_A:-}" && -n "${ORIG_A_CANDIDATE:-}" ]]; then
    restore_label "${SELECTED_NODE_A}" "${CANDIDATE_LABEL_KEY}" "${ORIG_A_CANDIDATE}" >/dev/null
  fi
  if [[ -n "${SELECTED_NODE_A:-}" && -n "${ORIG_A_PACK_TARGET:-}" ]]; then
    restore_label "${SELECTED_NODE_A}" "${PACK_TARGET_LABEL_KEY}" "${ORIG_A_PACK_TARGET}" >/dev/null
  fi
  if [[ -n "${SELECTED_NODE_B:-}" && -n "${ORIG_B_CANDIDATE:-}" ]]; then
    restore_label "${SELECTED_NODE_B}" "${CANDIDATE_LABEL_KEY}" "${ORIG_B_CANDIDATE}" >/dev/null
  fi
  if [[ -n "${SELECTED_NODE_B:-}" && -n "${ORIG_B_PACK_TARGET:-}" ]]; then
    restore_label "${SELECTED_NODE_B}" "${PACK_TARGET_LABEL_KEY}" "${ORIG_B_PACK_TARGET}" >/dev/null
  fi

  if [[ ${rc} -eq 0 ]]; then
    echo "Cleanup complete: restored labels and removed step 28 test pods."
  else
    echo "Cleanup complete after failure. Exit code: ${rc}" >&2
  fi
  exit ${rc}
}

resolve_kubectl

if ! command -v jq >/dev/null 2>&1; then
  echo "ERROR: jq is required for this validation script." >&2
  exit 1
fi

strategy="$(resolve_strategy)"
strategy="${strategy:-pack}"

if [[ "${strategy}" != "pack" && "${strategy}" != "spread" ]]; then
  echo "ERROR: unsupported scoring strategy: ${strategy}" >&2
  exit 1
fi

if [[ -z "${NODE_A}" || -z "${NODE_B}" ]]; then
  workers_raw="$("${KUBECTL_BIN}" get nodes -l '!node-role.kubernetes.io/control-plane' -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}')"
  if [[ -z "${workers_raw}" ]]; then
    workers_raw="$("${KUBECTL_BIN}" get nodes -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}')"
  fi

  NODE_A="${NODE_A:-$(echo "${workers_raw}" | awk 'NF {print; exit}')}"
  NODE_B="${NODE_B:-$(echo "${workers_raw}" | awk 'NF {c++; if (c == 2) {print; exit}}')}"

  if [[ -z "${NODE_A}" || -z "${NODE_B}" ]]; then
    echo "ERROR: need at least 2 nodes for step 28 validation." >&2
    exit 1
  fi
fi

if [[ "${NODE_A}" == "${NODE_B}" ]]; then
  echo "ERROR: NODE_A and NODE_B must be different nodes." >&2
  exit 1
fi

SELECTED_NODE_A="${NODE_A}"
SELECTED_NODE_B="${NODE_B}"

ORIG_A_CANDIDATE="$("${KUBECTL_BIN}" get node "${SELECTED_NODE_A}" -o json | jq -r --arg k "${CANDIDATE_LABEL_KEY}" '.metadata.labels[$k] // ""')"
ORIG_A_PACK_TARGET="$("${KUBECTL_BIN}" get node "${SELECTED_NODE_A}" -o json | jq -r --arg k "${PACK_TARGET_LABEL_KEY}" '.metadata.labels[$k] // ""')"
ORIG_B_CANDIDATE="$("${KUBECTL_BIN}" get node "${SELECTED_NODE_B}" -o json | jq -r --arg k "${CANDIDATE_LABEL_KEY}" '.metadata.labels[$k] // ""')"
ORIG_B_PACK_TARGET="$("${KUBECTL_BIN}" get node "${SELECTED_NODE_B}" -o json | jq -r --arg k "${PACK_TARGET_LABEL_KEY}" '.metadata.labels[$k] // ""')"

trap cleanup EXIT

"${KUBECTL_BIN}" -n "${NAMESPACE}" delete pod "${OCCUPIER_POD}" --ignore-not-found=true >/dev/null
"${KUBECTL_BIN}" -n "${NAMESPACE}" delete pod "${PROBE_POD}" --ignore-not-found=true >/dev/null

"${KUBECTL_BIN}" label node "${SELECTED_NODE_A}" "${CANDIDATE_LABEL_KEY}=true" --overwrite >/dev/null
"${KUBECTL_BIN}" label node "${SELECTED_NODE_A}" "${PACK_TARGET_LABEL_KEY}=true" --overwrite >/dev/null
"${KUBECTL_BIN}" label node "${SELECTED_NODE_B}" "${CANDIDATE_LABEL_KEY}=true" --overwrite >/dev/null
"${KUBECTL_BIN}" label node "${SELECTED_NODE_B}" "${PACK_TARGET_LABEL_KEY}-" >/dev/null || true

echo "Using nodes: A=${SELECTED_NODE_A}, B=${SELECTED_NODE_B}, scheduler=${SCHEDULER_NAME}, strategy=${strategy}"

cat <<EOF | "${KUBECTL_BIN}" apply -f - >/dev/null
apiVersion: v1
kind: Pod
metadata:
  name: ${OCCUPIER_POD}
  namespace: ${NAMESPACE}
spec:
  schedulerName: ${SCHEDULER_NAME}
  restartPolicy: Never
  nodeSelector:
    ${PACK_TARGET_LABEL_KEY}: "true"
  containers:
    - name: worker
      image: busybox:1.36
      command: ["sh", "-c", "echo occupy one GPU on node A; sleep 600"]
      resources:
        requests:
          nvidia.com/gpu: "1"
        limits:
          nvidia.com/gpu: "1"
EOF

occupier_node="$(wait_for_pod_assignment "${OCCUPIER_POD}" "${WAIT_TIMEOUT_SECONDS}")"
echo "Occupier assigned to: ${occupier_node}"
if [[ "${occupier_node}" != "${SELECTED_NODE_A}" ]]; then
  echo "FAIL: occupier pod expected on ${SELECTED_NODE_A}, got ${occupier_node}" >&2
  exit 1
fi

cat <<EOF | "${KUBECTL_BIN}" apply -f - >/dev/null
apiVersion: v1
kind: Pod
metadata:
  name: ${PROBE_POD}
  namespace: ${NAMESPACE}
spec:
  schedulerName: ${SCHEDULER_NAME}
  restartPolicy: Never
  nodeSelector:
    ${CANDIDATE_LABEL_KEY}: "true"
  containers:
    - name: worker
      image: busybox:1.36
      command: ["sh", "-c", "echo score probe scheduled; sleep 600"]
      resources:
        requests:
          nvidia.com/gpu: "1"
        limits:
          nvidia.com/gpu: "1"
EOF

probe_node="$(wait_for_pod_assignment "${PROBE_POD}" "${WAIT_TIMEOUT_SECONDS}")"
if [[ "${strategy}" == "pack" ]]; then
  expected_node="${SELECTED_NODE_A}"
else
  expected_node="${SELECTED_NODE_B}"
fi

echo "Probe assigned to: ${probe_node}"
echo "Expected node for strategy ${strategy}: ${expected_node}"

if [[ "${probe_node}" != "${expected_node}" ]]; then
  echo "FAIL: step 28 score validation mismatch." >&2
  "${KUBECTL_BIN}" -n "${NAMESPACE}" get pod "${OCCUPIER_POD}" "${PROBE_POD}" -o wide >&2 || true
  "${KUBECTL_BIN}" -n "${NAMESPACE}" get events --field-selector "involvedObject.kind=Pod,involvedObject.name=${PROBE_POD}" --sort-by=.lastTimestamp >&2 || true
  exit 1
fi

echo "PASS: step 28 score validation succeeded."
