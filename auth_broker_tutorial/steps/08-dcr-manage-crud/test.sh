#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"

parse_common_args_strict "$@"

step_header "Step 08: Verifying RFC 7592 DCR CRUD & Conformance"

require_go_project

dcr_file="$PROJECT_DIR/pkg/provider/dcr/dcr.go"
assert_contains "$dcr_file" "GetClient"
assert_contains "$dcr_file" "UpdateClient"
assert_contains "$dcr_file" "DeleteClient"
assert_contains "$dcr_file" "SetClientToken"
assert_contains "$PROJECT_DIR/pkg/provider/dcr/dcr_test.go" "RunConformance"

if curl -fsS "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/.well-known/openid-configuration" >/dev/null 2>&1; then
  info "Local Keycloak detected at $KEYCLOAK_URL; minting IAT for live DCR conformance test"
  iat="$(kc_create_iat "$KEYCLOAK_URL" "$KEYCLOAK_REALM")"
  if (cd "$PROJECT_DIR" && KEYCLOAK_URL="$KEYCLOAK_URL" KEYCLOAK_REALM="$KEYCLOAK_REALM" KEYCLOAK_IAT="$iat" go test -v ./pkg/provider/dcr/...); then
    pass "DCR passed mock + live Keycloak conformance tests"
  else
    fail "DCR tests failed against live Keycloak"
  fi
else
  warn "Local Keycloak not reachable at $KEYCLOAK_URL; running mock DCR tests only"
  if (cd "$PROJECT_DIR" && go test -v ./pkg/provider/dcr/...); then
    pass "DCR mock conformance tests passed"
  else
    fail "DCR tests failed"
  fi
fi

summarize_tests
