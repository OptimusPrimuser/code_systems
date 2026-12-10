#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 19: Installing CRDs into kind Cluster"

require_operator_project
kubectl config use-context "kind-${CLUSTER_NAME}" >/dev/null

info "Running 'make install' in $PROJECT_DIR"
(cd "$PROJECT_DIR" && make install)

pass "Installed IdentityProvider and AuthClient CRDs into kind-$CLUSTER_NAME"
