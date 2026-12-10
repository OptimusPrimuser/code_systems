#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"

SCRIPT_EXTRA_USAGE="  --keep-project             Keep the generated project directory (default)
  --purge                    Also delete the project directory and .tutorial.env"
parse_common_args "$@"
set -- "${REMAINING_ARGS[@]+"${REMAINING_ARGS[@]}"}"

KEEP_PROJECT=1
PURGE=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --keep-project)
      KEEP_PROJECT=1
      shift
      ;;
    --purge)
      PURGE=1
      KEEP_PROJECT=0
      shift
      ;;
    *)
      fail "Unknown argument: $1 (supported: --keep-project, --purge)"
      ;;
  esac
done

step_header "Step 26: Cleaning Up Cluster, Keycloak Container & Demo Resources"

if kind get clusters 2>/dev/null | grep -Fxq "$CLUSTER_NAME"; then
  info "Deleting demo and IdP namespaces ($DEMO_NS, $IDP_NS)"
  kubectl_ctx delete namespace "$DEMO_NS" --ignore-not-found=true --wait=true >/dev/null 2>&1 || true
  kubectl_ctx delete namespace "$IDP_NS" --ignore-not-found=true --wait=true >/dev/null 2>&1 || true

  if [[ -f "$PROJECT_DIR/Makefile" ]]; then
    kubectl config use-context "kind-${CLUSTER_NAME}" >/dev/null 2>&1 || true
    info "Running 'make undeploy ignore-not-found=true'"
    (cd "$PROJECT_DIR" && make undeploy ignore-not-found=true) || true

    info "Running 'make uninstall ignore-not-found=true'"
    (cd "$PROJECT_DIR" && make uninstall ignore-not-found=true) || true
  fi

  info "Deleting kind cluster '$CLUSTER_NAME'"
  kind delete cluster --name "$CLUSTER_NAME"
else
  info "Kind cluster '$CLUSTER_NAME' is not present; skipping cluster teardown."
fi

if "$CONTAINER_TOOL" ps -a --format '{{.Names}}' 2>/dev/null | grep -Fxq "$KEYCLOAK_CONTAINER"; then
  info "Removing local Keycloak container '$KEYCLOAK_CONTAINER'"
  "$CONTAINER_TOOL" rm -f "$KEYCLOAK_CONTAINER" >/dev/null
else
  info "Local Keycloak container '$KEYCLOAK_CONTAINER' is not present."
fi

if [[ "$PURGE" -eq 1 && "$KEEP_PROJECT" -eq 0 ]]; then
  if [[ -d "$PROJECT_DIR" ]]; then
    if [[ ( -f "$PROJECT_DIR/PROJECT" || -f "$PROJECT_DIR/.auth-broker-project" ) && "$PROJECT_DIR" != "/" && "$PROJECT_DIR" != "$HOME" && "$PROJECT_DIR" != "$TUTORIAL_ROOT" ]]; then
      info "Removing generated project directory (--purge): $PROJECT_DIR"
      rm -rf "$PROJECT_DIR"
    else
      warn "Refusing to remove $PROJECT_DIR (missing project marker or unsafe target path)"
    fi
  fi
  rm -f "$TUTORIAL_CONFIG"
else
  info "Keeping generated project directory at $PROJECT_DIR (pass --purge to delete it)"
fi

pass "Cleanup completed"
