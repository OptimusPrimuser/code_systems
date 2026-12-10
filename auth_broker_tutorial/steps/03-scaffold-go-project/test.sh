#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 03: Verifying Go Project Scaffold"

require_go_project
assert_file_exists "$PROJECT_DIR/.auth-broker-project"
assert_contains "$PROJECT_DIR/go.mod" "module $REPO"

for d in cmd/authbroker pkg/broker pkg/provider/inmemory pkg/provider/dcr pkg/provider/keycloak pkg/providertest pkg/samlmeta; do
  if [[ -d "$PROJECT_DIR/$d" ]]; then
    pass "Directory exists: $d"
  else
    fail "Missing directory: $PROJECT_DIR/$d"
  fi
done

summarize_tests
