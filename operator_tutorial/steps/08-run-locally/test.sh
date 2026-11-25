#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/e2e.sh
source "$SCRIPT_DIR/../../common/e2e.sh"

parse_common_args_strict "$@"

step_header "Step 08: Running Operator Locally Against kind"

require_project

info "Switching kubectl context to kind-${CLUSTER_NAME}"
kubectl config use-context "kind-${CLUSTER_NAME}" >/dev/null

info "Running 'make install build' in $PROJECT_DIR"
(cd "$PROJECT_DIR" && make install build)

start_local_manager
run_app_e2e

summarize_tests
