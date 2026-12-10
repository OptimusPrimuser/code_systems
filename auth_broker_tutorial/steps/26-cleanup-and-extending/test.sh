#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 26: Verifying Cleanup"

if kind get clusters 2>/dev/null | grep -Fxq "$CLUSTER_NAME"; then
  fail "Kind cluster '$CLUSTER_NAME' still exists"
else
  pass "Kind cluster '$CLUSTER_NAME' is absent"
fi

if "$CONTAINER_TOOL" ps -a --format '{{.Names}}' 2>/dev/null | grep -Fxq "$KEYCLOAK_CONTAINER"; then
  fail "Keycloak container '$KEYCLOAK_CONTAINER' still exists"
else
  pass "Keycloak container '$KEYCLOAK_CONTAINER' is absent"
fi

summarize_tests
