#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 09: Testing Self-Healing & Drift Correction"

require_project

if [[ ! -x "$PROJECT_DIR/bin/manager" ]]; then
  info "Building manager binary first"
  (cd "$PROJECT_DIR" && make build)
fi

_step09_cleanup() {
  kubectl_ctx delete app app-sample -n "$DEMO_NS" --ignore-not-found --wait=true >/dev/null 2>&1 || true
  stop_local_manager
}

start_local_manager
trap _step09_cleanup EXIT

sample_file="$TUTORIAL_ROOT/solution/webapp_v1alpha1_app.yaml"
assert_file_exists "$sample_file"

kubectl_ctx create namespace "$DEMO_NS" --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null
kubectl_ctx delete app app-sample -n "$DEMO_NS" --ignore-not-found --wait=true >/dev/null 2>&1 || true

info "Applying App/app-sample in $DEMO_NS"
kubectl_ctx apply -n "$DEMO_NS" -f "$sample_file" >/dev/null

_dep_exists() {
  kubectl_ctx get deployment app-sample -n "$DEMO_NS" >/dev/null 2>&1
}

_svc_exists() {
  kubectl_ctx get service app-sample -n "$DEMO_NS" >/dev/null 2>&1
}

wait_for 60 "Deployment app-sample is created" _dep_exists
wait_for 60 "Service app-sample is created" _svc_exists

# 1. Delete Deployment and verify recreation
old_dep_uid="$(kubectl_ctx get deployment app-sample -n "$DEMO_NS" -o jsonpath='{.metadata.uid}')"
info "Deleting Deployment app-sample (UID $old_dep_uid) to test self-healing"
kubectl_ctx delete deployment app-sample -n "$DEMO_NS" >/dev/null

_dep_recreated() {
  local uid
  uid="$(kubectl_ctx get deployment app-sample -n "$DEMO_NS" -o jsonpath='{.metadata.uid}' 2>/dev/null || true)"
  [[ -n "$uid" && "$uid" != "$old_dep_uid" ]]
}
wait_for 60 "Deployment app-sample recreated after deletion" _dep_recreated

# 2. Scale Deployment out of band to 5 and verify reversion to 2
info "Scaling Deployment app-sample manually to 5 replicas"
kubectl_ctx scale deployment app-sample -n "$DEMO_NS" --replicas=5 >/dev/null

_dep_reverted_to_2() {
  local rep
  rep="$(kubectl_ctx get deployment app-sample -n "$DEMO_NS" -o jsonpath='{.spec.replicas}' 2>/dev/null || true)"
  [[ "$rep" == "2" ]]
}
wait_for 60 "Deployment replicas self-healed back to 2" _dep_reverted_to_2

# 3. Delete Service and verify recreation
old_svc_uid="$(kubectl_ctx get service app-sample -n "$DEMO_NS" -o jsonpath='{.metadata.uid}')"
info "Deleting Service app-sample (UID $old_svc_uid) to test self-healing"
kubectl_ctx delete service app-sample -n "$DEMO_NS" >/dev/null

_svc_recreated() {
  local uid
  uid="$(kubectl_ctx get service app-sample -n "$DEMO_NS" -o jsonpath='{.metadata.uid}' 2>/dev/null || true)"
  [[ -n "$uid" && "$uid" != "$old_svc_uid" ]]
}
wait_for 60 "Service app-sample recreated after deletion" _svc_recreated

info "Cleaning up demo App CR"
kubectl_ctx delete app app-sample -n "$DEMO_NS" --ignore-not-found --wait=true >/dev/null

summarize_tests
