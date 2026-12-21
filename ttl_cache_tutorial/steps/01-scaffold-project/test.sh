#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 01: Verifying Scaffolded Go Project"

require_project

assert_file_exists "$PROJECT_DIR/go.mod"
assert_file_exists "$PROJECT_DIR/cache.go"
assert_file_exists "$PROJECT_DIR/phase1_basic_test.go"
assert_file_exists "$PROJECT_DIR/phase2_cleanup_test.go"
assert_file_exists "$PROJECT_DIR/phase3_singleflight_test.go"
assert_file_exists "$PROJECT_DIR/phase4_resilience_test.go"

info "Checking that the project compiles cleanly in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -c -o /dev/null ./); then
  pass "Project compiles with go test -c"
else
  fail "Project failed to compile"
fi

summarize_tests
