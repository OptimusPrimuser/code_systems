#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 02: Verifying Basic TTL Cache & Lazy Expiry"

require_project

assert_contains "$PROJECT_DIR/cache.go" "sync."
assert_contains "$PROJECT_DIR/cache.go" "map["

info "Running TestPhase1_* with -race in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -race -v -run '^TestPhase1_' ./...); then
  pass "TestPhase1_* passed with -race"
else
  fail "TestPhase1_* failed"
fi

summarize_tests
