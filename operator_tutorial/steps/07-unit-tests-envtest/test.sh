#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 07: Running envtest Controller Suite"

require_project
assert_file_exists "$PROJECT_DIR/internal/controller/app_controller_test.go"
assert_contains "$PROJECT_DIR/internal/controller/app_controller_test.go" "Deployment"
assert_contains "$PROJECT_DIR/internal/controller/app_controller_test.go" "Service"

info "Running 'make test' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make test); then
  pass "make test passed"
else
  fail "make test failed"
fi

summarize_tests
