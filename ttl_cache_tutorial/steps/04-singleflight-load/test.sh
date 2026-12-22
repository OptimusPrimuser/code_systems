#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 04: Verifying Singleflight Loading"

require_project

assert_contains "$PROJECT_DIR/cache.go" "chan struct{}"
assert_contains "$PROJECT_DIR/cache.go" "GetOrLoad"

info "Running TestPhase3_* with -race in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -race -v -run '^TestPhase3_' ./...); then
  pass "TestPhase3_* passed with -race"
else
  fail "TestPhase3_* failed"
fi

summarize_tests
