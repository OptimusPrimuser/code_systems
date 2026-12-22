#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 03: Verifying Background Cleanup & Safe Close"

require_project

assert_contains "$PROJECT_DIR/cache.go" "NewTicker"
assert_contains "$PROJECT_DIR/cache.go" "Close()"

info "Running TestPhase2_* with -race in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -race -v -run '^TestPhase2_' ./...); then
  pass "TestPhase2_* passed with -race"
else
  fail "TestPhase2_* failed"
fi

summarize_tests
