#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 13: Verifying authbroker CLI Build"

require_go_project
assert_file_exists "$PROJECT_DIR/cmd/authbroker/main.go"

info "Running 'go vet ./...' and building bin/authbroker in $PROJECT_DIR"
(
  cd "$PROJECT_DIR"
  go vet ./...
  mkdir -p bin
  go build -o bin/authbroker ./cmd/authbroker
)
pass "Built $PROJECT_DIR/bin/authbroker"

if "$PROJECT_DIR/bin/authbroker" --help >/dev/null; then
  pass "authbroker --help exited 0"
else
  fail "authbroker --help failed"
fi

if curl -fsS "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/.well-known/openid-configuration" >/dev/null 2>&1; then
  out="$("$PROJECT_DIR/bin/authbroker" provider ping --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --username "$KEYCLOAK_ADMIN" --password "$KEYCLOAK_ADMIN_PASSWORD")"
  if printf '%s' "$out" | jq -e '.status == "ok"' >/dev/null 2>&1; then
    pass "authbroker provider ping succeeded against live Keycloak"
  else
    fail "Unexpected provider ping output: $out"
  fi
fi

summarize_tests
