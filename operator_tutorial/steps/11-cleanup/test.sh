#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 11: Verifying Cleanup"

if kind get clusters 2>/dev/null | grep -Fxq "$CLUSTER_NAME"; then
  fail "Kind cluster '$CLUSTER_NAME' still exists"
else
  pass "Kind cluster '$CLUSTER_NAME' has been deleted"
fi

summarize_tests
