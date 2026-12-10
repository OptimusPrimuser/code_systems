#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 20: Verifying IdentityProviderReconciler & Provider Factory"

require_operator_project

assert_contains "$PROJECT_DIR/internal/controller/provider_factory.go" "ProviderBuilder"
assert_contains "$PROJECT_DIR/internal/controller/identityprovider_controller.go" "Ping("
assert_contains "$PROJECT_DIR/internal/controller/identityprovider_controller.go" "SetStatusCondition"

info "Running 'make manifests build' and 'go vet ./...' in $PROJECT_DIR"
(
  cd "$PROJECT_DIR"
  make manifests build
  go vet ./...
)
pass "make manifests, build, and go vet succeeded"

assert_contains "$PROJECT_DIR/config/rbac/role.yaml" "identityproviders"
assert_contains "$PROJECT_DIR/config/rbac/role.yaml" "secrets"

summarize_tests
