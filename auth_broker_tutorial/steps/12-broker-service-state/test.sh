#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 12: Verifying Broker Service & State Store"

require_go_project

assert_contains "$PROJECT_DIR/pkg/broker/store.go" "StateStore"
assert_contains "$PROJECT_DIR/pkg/broker/service.go" "NewService"
assert_contains "$PROJECT_DIR/pkg/broker/service.go" "TokenAwareProvider"

info "Running 'go test -v ./pkg/broker/...' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -v ./pkg/broker/...); then
  pass "pkg/broker service and state store tests passed"
else
  fail "pkg/broker tests failed"
fi

summarize_tests
