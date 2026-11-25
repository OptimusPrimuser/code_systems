#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 00: Checking Prerequisites"

info "Container tool: $CONTAINER_TOOL (override with CONTAINER_TOOL=docker|podman)"
require_cmd go "$CONTAINER_TOOL" kind kubectl kubebuilder make

goversion="$(go env GOVERSION)"
# Extract major and minor version from strings like go1.22.5 or go1.26rc1
if [[ "$goversion" =~ ^go([0-9]+)\.([0-9]+) ]]; then
  major="${BASH_REMATCH[1]}"
  minor="${BASH_REMATCH[2]}"
  if (( major > 1 || (major == 1 && minor >= 22) )); then
    pass "Go version >= 1.22 (found $goversion)"
  else
    fail "Go version >= 1.22 is required (found $goversion)"
  fi
else
  fail "Could not parse Go version from 'go env GOVERSION': $goversion"
fi

if "$CONTAINER_TOOL" info >/dev/null 2>&1; then
  pass "$CONTAINER_TOOL is working"
else
  fail "$CONTAINER_TOOL is not reachable ('$CONTAINER_TOOL info' failed). Ensure it is running and verify permissions."
fi

if [[ "$CONTAINER_TOOL" == "podman" ]]; then
  rootless="$(podman info --format '{{.Host.Security.Rootless}}' 2>/dev/null || echo unknown)"
  if [[ "$rootless" == "true" ]]; then
    warn "Rootless Podman detected: kind requires cgroup v2 with controller delegation (see steps/01-cluster-setup/README.md)."
  fi
  info "KIND_EXPERIMENTAL_PROVIDER=$KIND_EXPERIMENTAL_PROVIDER"
fi

summarize_tests
