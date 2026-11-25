#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 01: Setting Up Kind Cluster ($CLUSTER_NAME)"

info "Using container tool: $CONTAINER_TOOL"
if [[ "$CONTAINER_TOOL" == "podman" ]]; then
  info "KIND_EXPERIMENTAL_PROVIDER=$KIND_EXPERIMENTAL_PROVIDER"
fi

if kind get clusters 2>/dev/null | grep -Fxq "$CLUSTER_NAME"; then
  info "Kind cluster '$CLUSTER_NAME' already exists; skipping creation."
else
  info "Creating kind cluster '$CLUSTER_NAME'"
  kind create cluster --name "$CLUSTER_NAME"
fi

pass "Kind cluster '$CLUSTER_NAME' is present"
