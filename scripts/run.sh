#!/usr/bin/env bash
set -euo pipefail

PROFILE="${PROFILE:-orion-multi}"
NODES="${NODES:-3}"
DRIVER="${DRIVER:-docker}"

usage() {
  cat <<EOF
Usage: $(basename "$0") <start|stop|status|delete>

Environment variables:
  PROFILE  Minikube profile name (default: orion-multi)
  NODES    Number of nodes for start (default: 3)
  DRIVER   Minikube driver for start (default: docker)
EOF
}

if [[ $# -ne 1 ]]; then
  usage
  exit 1
fi

case "$1" in
  start)
    minikube start -p "${PROFILE}" --nodes="${NODES}" --driver="${DRIVER}"
    kubectl get nodes -o wide
    ;;
  stop)
    minikube stop -p "${PROFILE}"
    ;;
  status)
    minikube profile list
    kubectl get nodes -o wide
    ;;
  delete)
    minikube delete -p "${PROFILE}"
    ;;
  *)
    usage
    exit 1
    ;;
esac
