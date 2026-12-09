#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

parse_common_args_strict "$@"

step_header "Step 10: Building Image & Deploying Operator in Cluster"

require_project

info "Switching kubectl context to kind-${CLUSTER_NAME}"
kubectl config use-context "kind-${CLUSTER_NAME}" >/dev/null

if [[ "$CONTAINER_TOOL" == "podman" && -f "$PROJECT_DIR/.dockerignore" ]]; then
  if grep -qx '\*\*' "$PROJECT_DIR/.dockerignore" && ! grep -Eq '^!(cmd|\*/)' "$PROJECT_DIR/.dockerignore"; then
    warn "Podman/Buildah skips directories matched by '**' in .dockerignore (buildah#6417)."
    warn "If the build fails with 'package cmd/main.go is not in std', add !cmd, !api, !api/v1alpha1, !internal, !internal/controller (or !*/) above !**/*.go in $PROJECT_DIR/.dockerignore."
  fi
fi

info "Building operator image $IMG with $CONTAINER_TOOL"
(cd "$PROJECT_DIR" && make docker-build CONTAINER_TOOL="$CONTAINER_TOOL" IMG="$IMG")

if [[ "$CONTAINER_TOOL" == "podman" ]]; then
  archive_dir="$(mktemp -d /tmp/app-operator-image.XXXXXX)"
  trap 'rm -rf "$archive_dir"' EXIT
  info "Saving image to archive and loading into kind (podman)"
  podman save -o "$archive_dir/image.tar" "$IMG"
  kind load image-archive "$archive_dir/image.tar" --name "$CLUSTER_NAME"
else
  info "Loading image '$IMG' into kind cluster '$CLUSTER_NAME'"
  kind load docker-image "$IMG" --name "$CLUSTER_NAME"
fi

info "Deploying operator manifests to namespace $OPERATOR_NS"
(cd "$PROJECT_DIR" && make deploy IMG="$IMG")

pass "Operator deployed into cluster ($OPERATOR_NS)"
