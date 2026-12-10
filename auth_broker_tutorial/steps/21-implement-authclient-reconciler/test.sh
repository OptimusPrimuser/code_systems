#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 21: Verifying AuthClientReconciler CRUD & Secret Output"

require_operator_project

ac_ctrl="$PROJECT_DIR/internal/controller/authclient_controller.go"
assert_contains "$ac_ctrl" "CreateOrUpdate"
assert_contains "$ac_ctrl" "SetControllerReference"
assert_contains "$ac_ctrl" "CreateClient"
assert_contains "$ac_ctrl" "UpdateClient"

info "Running 'make manifests build' and 'go vet ./...' in $PROJECT_DIR"
(
  cd "$PROJECT_DIR"
  make manifests build
  go vet ./...
)
pass "make manifests, build, and go vet succeeded"

assert_contains "$PROJECT_DIR/config/rbac/role.yaml" "authclients"
assert_contains "$PROJECT_DIR/config/rbac/role.yaml" "secrets"

summarize_tests
