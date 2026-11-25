#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 02: Verifying Kubebuilder Project Scaffold"

info "Checking project '$PROJECT_NAME' at $PROJECT_DIR (repo '$REPO')"
require_project
assert_file_exists "$PROJECT_DIR/PROJECT"
assert_contains "$PROJECT_DIR/PROJECT" "projectName: $PROJECT_NAME"
assert_contains "$PROJECT_DIR/go.mod" "module $REPO"
assert_file_exists "$PROJECT_DIR/cmd/main.go"
assert_file_exists "$PROJECT_DIR/Makefile"

info "Running 'make build' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make build); then
  pass "make build succeeded"
else
  fail "make build failed"
fi

assert_file_exists "$PROJECT_DIR/bin/manager"

summarize_tests
