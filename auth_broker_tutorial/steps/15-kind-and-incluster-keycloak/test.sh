#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"

parse_common_args_strict "$@"

step_header "Step 15: Verifying kind Cluster & In-Cluster Keycloak"

if kind get clusters 2>/dev/null | grep -Fxq "$CLUSTER_NAME"; then
  pass "kind cluster '$CLUSTER_NAME' exists"
else
  fail "kind cluster '$CLUSTER_NAME' not found (run apply.sh first)"
fi

if kubectl_ctx get deployment keycloak -n "$IDP_NS" >/dev/null 2>&1; then
  pass "Keycloak deployment exists in $IDP_NS"
else
  fail "Keycloak deployment missing in $IDP_NS"
fi

if kubectl_ctx get secret keycloak-admin-creds -n "$DEMO_NS" >/dev/null 2>&1; then
  pass "Secret keycloak-admin-creds exists in $DEMO_NS"
else
  fail "Secret keycloak-admin-creds missing in $DEMO_NS"
fi

start_keycloak_port_forward 18080
kc_wait_ready "http://127.0.0.1:18080" "$KEYCLOAK_REALM"

summarize_tests
