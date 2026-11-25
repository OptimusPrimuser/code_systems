#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 05: Verifying Installed CRD & Schema Validation"

if kubectl_ctx get crd apps.webapp.example.com >/dev/null 2>&1; then
  pass "CRD apps.webapp.example.com exists"
else
  fail "CRD apps.webapp.example.com not found. Run apply.sh first."
fi

_crd_established() {
  local st
  st="$(kubectl_ctx get crd apps.webapp.example.com -o jsonpath='{.status.conditions[?(@.type=="Established")].status}' 2>/dev/null || true)"
  [[ "$st" == "True" ]]
}

wait_for 60 "CRD apps.webapp.example.com is Established" _crd_established

kubectl_ctx create namespace "$DEMO_NS" --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null

valid_sample="$TUTORIAL_ROOT/solution/webapp_v1alpha1_app.yaml"
invalid_sample="$TUTORIAL_ROOT/solution/invalid_app.yaml"
assert_file_exists "$valid_sample"
assert_file_exists "$invalid_sample"

if kubectl_ctx apply --dry-run=server -n "$DEMO_NS" -f "$valid_sample" >/dev/null 2>&1; then
  pass "Server dry-run accepted valid sample CR"
else
  fail "Server dry-run rejected valid sample CR ($valid_sample)"
fi

set +e
invalid_out="$(kubectl_ctx apply --dry-run=server -n "$DEMO_NS" -f "$invalid_sample" 2>&1)"
invalid_rc=$?
set -e

if [[ "$invalid_rc" -ne 0 ]] && grep -qi "replicas" <<< "$invalid_out"; then
  pass "Server dry-run rejected invalid CR mentioning 'replicas'"
else
  fail "Expected server dry-run of invalid CR to fail mentioning 'replicas' (rc=$invalid_rc, output='$invalid_out')"
fi

info "Testing server-side defaulting for omitted spec.replicas"
kubectl_ctx delete app app-default-test -n "$DEMO_NS" --ignore-not-found >/dev/null 2>&1 || true
kubectl_ctx apply -n "$DEMO_NS" -f - >/dev/null <<'EOF'
apiVersion: webapp.example.com/v1alpha1
kind: App
metadata:
  name: app-default-test
spec:
  image: nginx:1.27
EOF

actual_replicas="$(kubectl_ctx get app app-default-test -n "$DEMO_NS" -o jsonpath='{.spec.replicas}')"
kubectl_ctx delete app app-default-test -n "$DEMO_NS" --ignore-not-found >/dev/null 2>&1 || true
assert_eq "1" "$actual_replicas" "Defaulted spec.replicas == 1 when omitted"

if kubectl_ctx explain app.spec >/dev/null 2>&1; then
  pass "kubectl explain app.spec succeeded"
else
  fail "kubectl explain app.spec failed"
fi

summarize_tests
