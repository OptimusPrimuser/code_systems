#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 05: Verifying Provider Interface & In-Memory Driver"

require_go_project

assert_contains "$PROJECT_DIR/pkg/provider/provider.go" "CreateClient"
assert_contains "$PROJECT_DIR/pkg/provider/provider.go" "GetClient"
assert_contains "$PROJECT_DIR/pkg/provider/provider.go" "UpdateClient"
assert_contains "$PROJECT_DIR/pkg/provider/provider.go" "DeleteClient"
assert_contains "$PROJECT_DIR/pkg/provider/provider.go" "Registry"
assert_contains "$PROJECT_DIR/pkg/provider/inmemory/inmemory.go" "New()"

info "Running 'go build ./pkg/provider/...' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go build ./pkg/provider/... && go vet ./pkg/provider/...); then
  pass "pkg/provider compiles and passes go vet"
else
  fail "pkg/provider build/vet failed"
fi

summarize_tests
