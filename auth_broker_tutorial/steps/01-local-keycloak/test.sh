#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"

parse_common_args_strict "$@"

step_header "Step 01: Verifying Local Keycloak"

if "$CONTAINER_TOOL" ps --format '{{.Names}}' | grep -Fxq "$KEYCLOAK_CONTAINER"; then
  pass "Container '$KEYCLOAK_CONTAINER' is running"
else
  fail "Container '$KEYCLOAK_CONTAINER' is not running (run apply.sh first)"
fi

kc_wait_ready "$KEYCLOAK_URL" "$KEYCLOAK_REALM"

tok="$(kc_admin_token "$KEYCLOAK_URL")"
if [[ -n "$tok" ]]; then
  pass "Admin login succeeded"
fi

iat="$(kc_create_iat "$KEYCLOAK_URL" "$KEYCLOAK_REALM")"
if [[ -n "$iat" ]]; then
  pass "Minted sample DCR Initial Access Token"
fi

summarize_tests
