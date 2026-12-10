#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 23: Running Controller Unit & envtest Integration Tests"

require_operator_project

if grep -Rqs "IdentityProvider" "$PROJECT_DIR/internal/controller/"*_test.go && \
   grep -Rqs "AuthClient" "$PROJECT_DIR/internal/controller/"*_test.go && \
   grep -Rqs "Secret" "$PROJECT_DIR/internal/controller/"*_test.go; then
  pass "Controller tests reference IdentityProvider, AuthClient, and Secret"
else
  fail "Controller *_test.go files must test IdentityProvider, AuthClient, and Secret"
fi

info "Running 'make test' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make test); then
  pass "make test (envtest) passed"
else
  fail "make test failed"
fi

summarize_tests
