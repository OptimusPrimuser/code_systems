#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 18: Verifying AuthClient CRD Types & Validation"

require_operator_project

info "Running 'make generate manifests' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make generate manifests); then
  pass "make generate manifests succeeded"
else
  fail "make generate manifests failed"
fi

crd="$PROJECT_DIR/config/crd/bases/identity.example.com_authclients.yaml"
assert_contains "$crd" "providerRef"
assert_contains "$crd" "oauth2"
assert_contains "$crd" "oidc"
assert_contains "$crd" "saml"
assert_contains "$crd" "outputSecretName"
assert_contains "$crd" "syncInterval"
assert_contains "$crd" "x-kubernetes-validations"
assert_contains "$crd" "additionalPrinterColumns"

if (cd "$PROJECT_DIR" && make build); then
  pass "make build succeeded"
else
  fail "make build failed"
fi

summarize_tests
