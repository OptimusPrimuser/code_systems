#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/e2e.sh
source "$SCRIPT_DIR/../../common/e2e.sh"

parse_common_args_strict "$@"

step_header "Step 10: Verifying In-Cluster Operator Deployment"

if pgrep -f "bin/manager" >/dev/null 2>&1; then
  warn "Detected a local 'bin/manager' process still running!"
  warn "Stop local manager processes before testing the in-cluster Deployment."
  fail "Conflicting local bin/manager process is running"
fi
pass "No conflicting local bin/manager process is running"

TEST_PASSED=0
_print_manager_logs_on_failure() {
  if [[ "$TEST_PASSED" -ne 1 ]]; then
    warn "Test failed; pod status and recent controller-manager logs from $OPERATOR_NS:"
    kubectl_ctx get pods -n "$OPERATOR_NS" -o wide >&2 || true
    kubectl_ctx logs -n "$OPERATOR_NS" "deployment/${MANAGER_DEPLOY}" --tail=50 >&2 || true
    warn "If the pod shows ErrImagePull/ImagePullBackOff, check that IMG ($IMG) matches the loaded image name (podman images use the localhost/ prefix)."
  fi
}
trap _print_manager_logs_on_failure EXIT

info "Waiting for deployment/${MANAGER_DEPLOY} in $OPERATOR_NS"
if kubectl_ctx rollout status "deployment/${MANAGER_DEPLOY}" -n "$OPERATOR_NS" --timeout=180s >/dev/null; then
  pass "Deployment ${MANAGER_DEPLOY} rolled out"
else
  fail "Deployment ${MANAGER_DEPLOY} failed to roll out"
fi

_manager_pod_running() {
  local phases
  phases="$(kubectl_ctx get pods -n "$OPERATOR_NS" -l control-plane=controller-manager -o jsonpath='{.items[*].status.phase}' 2>/dev/null || true)"
  [[ "$phases" == *"Running"* ]]
}
wait_for 60 "Controller manager pod is Running" _manager_pod_running

run_app_e2e

TEST_PASSED=1
summarize_tests
