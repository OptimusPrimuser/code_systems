#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 06: Verifying Reconciler Implementation & RBAC"

require_project

info "Running 'make build' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make build); then
  pass "make build succeeded"
else
  fail "make build failed"
fi

info "Running 'go vet ./...' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go vet ./...); then
  pass "go vet ./... succeeded"
else
  fail "go vet ./... failed"
fi

assert_contains "$PROJECT_DIR/config/rbac/role.yaml" "deployments"
assert_contains "$PROJECT_DIR/config/rbac/role.yaml" "services"
assert_contains "$PROJECT_DIR/internal/controller/app_controller.go" "SetControllerReference"
assert_contains "$PROJECT_DIR/internal/controller/app_controller.go" "Owns("

summarize_tests
