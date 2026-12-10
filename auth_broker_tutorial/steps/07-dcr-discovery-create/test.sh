#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 07: Verifying DCR Discovery & Client Creation"

require_go_project

dcr_file="$PROJECT_DIR/pkg/provider/dcr/dcr.go"
assert_contains "$dcr_file" "Discover"
assert_contains "$dcr_file" "CreateClient"
assert_contains "$dcr_file" "openid-configuration"

info "Running 'go test -v ./pkg/provider/dcr/...' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -v ./pkg/provider/dcr/...); then
  pass "DCR discovery and create tests passed"
else
  fail "DCR tests failed"
fi

summarize_tests
