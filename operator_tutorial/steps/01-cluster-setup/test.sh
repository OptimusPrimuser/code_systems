#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 01: Verifying Kind Cluster ($CLUSTER_NAME)"

if kubectl config get-contexts -o name | grep -Fxq "kind-${CLUSTER_NAME}"; then
  pass "kubeconfig context kind-${CLUSTER_NAME} exists"
else
  fail "kubeconfig context kind-${CLUSTER_NAME} not found. Run apply.sh first."
fi

if kubectl_ctx cluster-info >/dev/null 2>&1; then
  pass "kubectl cluster-info succeeded"
else
  fail "kubectl cluster-info failed for context kind-${CLUSTER_NAME}"
fi

_all_nodes_ready() {
  local statuses
  statuses="$(kubectl_ctx get nodes -o jsonpath='{range .items[*]}{.status.conditions[?(@.type=="Ready")].status}{"\n"}{end}' 2>/dev/null || true)"
  [[ -n "$statuses" ]] || return 1
  while IFS= read -r st; do
    [[ "$st" == "True" ]] || return 1
  done <<< "$statuses"
}

wait_for 120 "all cluster nodes are Ready" _all_nodes_ready

summarize_tests
