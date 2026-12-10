#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"
# shellcheck source=../../common/e2e.sh
source "$SCRIPT_DIR/../../common/e2e.sh"

parse_common_args_strict "$@"

step_header "Step 25: Verifying In-Cluster Operator Deployment"

require_operator_project

if pgrep -f "$PROJECT_DIR/bin/manager" >/dev/null 2>&1; then
  warn "A local bin/manager process is still running! Stop it so it does not compete with the in-cluster Deployment."
fi

info "Waiting for Deployment/$MANAGER_DEPLOY rollout in $OPERATOR_NS"
if kubectl_ctx rollout status "deployment/$MANAGER_DEPLOY" -n "$OPERATOR_NS" --timeout=180s; then
  pass "Operator deployment $MANAGER_DEPLOY is ready"
else
  fail "Operator deployment $MANAGER_DEPLOY failed to roll out"
fi

start_keycloak_port_forward 18080
run_operator_e2e "http://keycloak.${IDP_NS}.svc.cluster.local:8080" "http://127.0.0.1:18080" 0

summarize_tests
