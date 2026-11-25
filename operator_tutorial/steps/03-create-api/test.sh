#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 03: Verifying API & Controller Scaffold"

require_project
assert_file_exists "$PROJECT_DIR/api/v1alpha1/app_types.go"
assert_file_exists "$PROJECT_DIR/internal/controller/app_controller.go"
assert_file_exists "$PROJECT_DIR/internal/controller/suite_test.go"
assert_file_exists "$PROJECT_DIR/config/samples/webapp_v1alpha1_app.yaml"
assert_contains "$PROJECT_DIR/PROJECT" "kind: App"

info "Running 'make build' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make build); then
  pass "make build succeeded"
else
  fail "make build failed"
fi

summarize_tests
