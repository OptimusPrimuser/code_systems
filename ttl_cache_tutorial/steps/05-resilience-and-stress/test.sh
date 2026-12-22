#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 05: Verifying Resilience & Full Race Stress Suite"

require_project

assert_contains "$PROJECT_DIR/cache.go" "recover("
assert_not_contains "$PROJECT_DIR/cache.go" "ErrNotImplemented"

info "Running full suite with -race -count=5 in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -race -count=5 -v ./...); then
  pass "Full test suite passed with -race -count=5"
else
  fail "Test suite failed"
fi

summarize_tests
