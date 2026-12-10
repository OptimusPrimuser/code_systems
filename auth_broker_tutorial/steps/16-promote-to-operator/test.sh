#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 16: Verifying Kubebuilder Operator Promotion"

require_operator_project
assert_file_exists "$PROJECT_DIR/pkg/broker/service.go"
assert_file_exists "$PROJECT_DIR/cmd/authbroker/main.go"
assert_file_exists "$PROJECT_DIR/api/v1alpha1/identityprovider_types.go"
assert_file_exists "$PROJECT_DIR/api/v1alpha1/authclient_types.go"
assert_file_exists "$PROJECT_DIR/internal/controller/identityprovider_controller.go"
assert_file_exists "$PROJECT_DIR/internal/controller/authclient_controller.go"

if grep -Eq 'COPY (\.|pkg/)' "$PROJECT_DIR/Dockerfile"; then
  pass "Dockerfile includes pkg/ in container build"
else
  fail "Dockerfile does not copy pkg/ into build context"
fi

info "Running 'make build' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make build); then
  pass "make build succeeded"
else
  fail "make build failed"
fi

summarize_tests
