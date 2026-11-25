#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 05: Installing CRD into Cluster ($CLUSTER_NAME)"

require_project

info "Switching kubectl context to kind-${CLUSTER_NAME} for 'make install'"
kubectl config use-context "kind-${CLUSTER_NAME}" >/dev/null

info "Running 'make install' in $PROJECT_DIR"
(cd "$PROJECT_DIR" && make install)

pass "CRD installed into cluster"
