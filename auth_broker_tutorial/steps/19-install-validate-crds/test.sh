#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 19: Verifying CRD Installation & API Schema Validation"

require_operator_project

for crd in identityproviders.identity.example.com authclients.identity.example.com; do
  if kubectl_ctx get crd "$crd" >/dev/null 2>&1; then
    pass "CRD installed: $crd"
  else
    fail "Missing CRD: $crd (run apply.sh first)"
  fi
done

info "Validating dry-run server validation on valid fixtures"
sed 's|__KEYCLOAK_URL__|http://keycloak.idp-system.svc.cluster.local:8080|g' \
  "$TUTORIAL_ROOT/solution/fixtures/idp_keycloak.yaml" | \
  kubectl_ctx apply --dry-run=server -n "$DEMO_NS" -f - >/dev/null
pass "Valid IdentityProvider fixture passed API server validation"

for f in authclient_oauth2.yaml authclient_oidc.yaml authclient_saml.yaml; do
  kubectl_ctx apply --dry-run=server -n "$DEMO_NS" -f "$TUTORIAL_ROOT/solution/fixtures/$f" >/dev/null
  pass "Valid fixture $f passed API server validation"
done

info "Verifying invalid_authclient.yaml is rejected by CEL/schema validation"
if kubectl_ctx apply --dry-run=server -n "$DEMO_NS" -f "$TUTORIAL_ROOT/solution/fixtures/invalid_authclient.yaml" >/dev/null 2>&1; then
  fail "Expected invalid_authclient.yaml to be rejected by API server"
else
  pass "Invalid AuthClient fixture rejected by API server validation"
fi

summarize_tests
