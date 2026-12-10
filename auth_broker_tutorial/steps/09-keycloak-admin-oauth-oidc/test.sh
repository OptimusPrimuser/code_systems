#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 09: Verifying Keycloak Admin REST Driver (OAuth2 & OIDC)"

require_go_project

kc_file="$PROJECT_DIR/pkg/provider/keycloak/keycloak.go"
assert_contains "$kc_file" "CreateClient"
assert_contains "$kc_file" "GetClient"
assert_contains "$kc_file" "client-secret"
assert_contains "$PROJECT_DIR/pkg/provider/keycloak/keycloak_test.go" "RunConformance"

if curl -fsS "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/.well-known/openid-configuration" >/dev/null 2>&1; then
  info "Running Keycloak tests against live Keycloak at $KEYCLOAK_URL"
  if (cd "$PROJECT_DIR" && KEYCLOAK_URL="$KEYCLOAK_URL" KEYCLOAK_REALM="$KEYCLOAK_REALM" KEYCLOAK_ADMIN="$KEYCLOAK_ADMIN" KEYCLOAK_ADMIN_PASSWORD="$KEYCLOAK_ADMIN_PASSWORD" go test -v ./pkg/provider/keycloak/...); then
    pass "Keycloak OAuth2/OIDC tests passed (mock + live)"
  else
    fail "Keycloak tests failed"
  fi
else
  warn "Local Keycloak not reachable at $KEYCLOAK_URL; running mock Keycloak tests only"
  if (cd "$PROJECT_DIR" && go test -v ./pkg/provider/keycloak/...); then
    pass "Keycloak mock tests passed"
  else
    fail "Keycloak tests failed"
  fi
fi

summarize_tests
