#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 04: Verifying CRD Types & Generated Manifests"

require_project

info "Running 'make generate manifests' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make generate manifests); then
  pass "make generate manifests succeeded"
else
  fail "make generate manifests failed"
fi

crd_file="$PROJECT_DIR/config/crd/bases/webapp.example.com_apps.yaml"
assert_contains "$crd_file" "image:"
assert_contains "$crd_file" "replicas:"
assert_contains "$crd_file" "port:"
assert_contains "$crd_file" "availableReplicas"
assert_contains "$crd_file" "minimum: 0"
assert_contains "$crd_file" "maximum: 10"
assert_contains "$crd_file" "default: 1"
assert_contains "$crd_file" "subresources"
assert_contains "$crd_file" "additionalPrinterColumns"

info "Running 'make build' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && make build); then
  pass "make build succeeded"
else
  fail "make build failed"
fi

summarize_tests
