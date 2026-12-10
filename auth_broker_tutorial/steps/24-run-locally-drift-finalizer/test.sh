#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"
# shellcheck source=../../common/e2e.sh
source "$SCRIPT_DIR/../../common/e2e.sh"

parse_common_args_strict "$@"

step_header "Step 24: Running Operator Locally (Drift Healing & Finalizer Test)"

require_operator_project
kubectl config use-context "kind-${CLUSTER_NAME}" >/dev/null

info "Building bin/manager in $PROJECT_DIR"
(cd "$PROJECT_DIR" && make build)

start_keycloak_port_forward 18080
start_local_manager

run_operator_e2e "http://127.0.0.1:18080" "http://127.0.0.1:18080" 1

summarize_tests
