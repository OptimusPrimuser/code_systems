#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 10: Verifying SAML 2.0 Metadata XML Helpers"

require_go_project

saml_file="$PROJECT_DIR/pkg/samlmeta/samlmeta.go"
assert_contains "$saml_file" "BuildSPMetadataXML"
assert_contains "$saml_file" "ParseIdPMetadataXML"
assert_contains "$saml_file" "GenerateSelfSignedCert"

info "Running 'go test -v ./pkg/samlmeta/...' in $PROJECT_DIR"
if (cd "$PROJECT_DIR" && go test -v ./pkg/samlmeta/...); then
  pass "pkg/samlmeta tests passed"
else
  fail "pkg/samlmeta tests failed"
fi

summarize_tests
