#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 06: Verifying Provider Conformance Suite"

require_go_project

assert_contains "$PROJECT_DIR/pkg/providertest/conformance.go" "RunConformance"
assert_contains "$PROJECT_DIR/pkg/provider/inmemory/inmemory_test.go" "RunConformance"

info "Running 'go test -v ./pkg/provider/inmemory/...' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -v ./pkg/provider/inmemory/...); then
  pass "inmemory passed conformance suite"
else
  fail "inmemory conformance tests failed"
fi

summarize_tests
