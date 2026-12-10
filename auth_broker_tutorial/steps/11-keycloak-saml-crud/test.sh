#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 11: Verifying Keycloak SAML 2.0 CRUD"

require_go_project

kc_file="$PROJECT_DIR/pkg/provider/keycloak/keycloak.go"
assert_contains "$kc_file" "ProtocolSAML"
assert_contains "$kc_file" "samlmeta"
assert_contains "$kc_file" "protocol/saml/descriptor"

if curl -fsS "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/.well-known/openid-configuration" >/dev/null 2>&1; then
  info "Running full 3-protocol Keycloak conformance against $KEYCLOAK_URL"
  if (cd "$PROJECT_DIR" && KEYCLOAK_URL="$KEYCLOAK_URL" KEYCLOAK_REALM="$KEYCLOAK_REALM" KEYCLOAK_ADMIN="$KEYCLOAK_ADMIN" KEYCLOAK_ADMIN_PASSWORD="$KEYCLOAK_ADMIN_PASSWORD" go test -v ./pkg/provider/keycloak/...); then
    pass "Keycloak OAuth2 + OIDC + SAML conformance passed (mock + live)"
  else
    fail "Keycloak conformance failed"
  fi
else
  warn "Local Keycloak not reachable at $KEYCLOAK_URL; running mock Keycloak tests only"
  if (cd "$PROJECT_DIR" && go test -v ./pkg/provider/keycloak/...); then
    pass "Keycloak 3-protocol mock conformance passed"
  else
    fail "Keycloak mock tests failed"
  fi
fi

summarize_tests
