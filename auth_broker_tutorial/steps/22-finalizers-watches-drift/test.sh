#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 22: Verifying Finalizers, Cross-Resource Watches & Drift Resync"

require_operator_project

ac_ctrl="$PROJECT_DIR/internal/controller/authclient_controller.go"
assert_contains "$ac_ctrl" "AddFinalizer"
assert_contains "$ac_ctrl" "RemoveFinalizer"
assert_contains "$ac_ctrl" "DeleteClient"
assert_contains "$ac_ctrl" "RequeueAfter"
assert_contains "$ac_ctrl" "Owns("
assert_contains "$ac_ctrl" "Watches("

info "Running 'make manifests build' and 'go vet ./...' in $PROJECT_DIR"
(
  cd "$PROJECT_DIR"
  make manifests build
  go vet ./...
)
pass "make manifests, build, and go vet succeeded"

summarize_tests
