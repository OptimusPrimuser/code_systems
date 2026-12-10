#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 04: Verifying Domain Model & Validation"

require_go_project

types_file="$PROJECT_DIR/pkg/broker/types.go"
assert_contains "$types_file" "ProtocolOAuth2"
assert_contains "$types_file" "ProtocolOIDC"
assert_contains "$types_file" "ProtocolSAML"
assert_contains "$types_file" "ClientSpec"
assert_contains "$types_file" "Validate()"

info "Running 'go test -v ./pkg/broker/...' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -v ./pkg/broker/...); then
  pass "pkg/broker tests passed"
else
  fail "pkg/broker tests failed"
fi

summarize_tests
