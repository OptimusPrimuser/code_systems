#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"

parse_common_args_strict "$@"

step_header "Step 15: Creating kind Cluster & In-Cluster Keycloak"

if kind get clusters 2>/dev/null | grep -Fxq "$CLUSTER_NAME"; then
  info "kind cluster '$CLUSTER_NAME' already exists"
else
  info "Creating kind cluster '$CLUSTER_NAME' (provider: $CONTAINER_TOOL)"
  if ! kind create cluster --name "$CLUSTER_NAME"; then
    if [[ "$CONTAINER_TOOL" == "podman" ]]; then
      warn "If rootless Podman failed with a cgroup error, re-run with:"
      warn "  systemd-run --user --scope --property=Delegate=yes $0"
    fi
    fail "Failed to create kind cluster '$CLUSTER_NAME'"
  fi
fi

kubectl config use-context "kind-${CLUSTER_NAME}" >/dev/null

info "Deploying Keycloak into namespace $IDP_NS"
kubectl_ctx create namespace "$IDP_NS" --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null
kubectl_ctx apply -n "$IDP_NS" -f "$TUTORIAL_ROOT/solution/keycloak/k8s-keycloak.yaml" >/dev/null

info "Waiting for Keycloak pod rollout in $IDP_NS (up to 180s)"
kubectl_ctx rollout status deployment/keycloak -n "$IDP_NS" --timeout=180s

start_keycloak_port_forward 18080
pf_url="http://127.0.0.1:18080"
kc_wait_ready "$pf_url" master
kc_ensure_realm "$pf_url" "$TUTORIAL_ROOT/solution/keycloak/broker-demo-realm.json"
kc_wait_ready "$pf_url" "$KEYCLOAK_REALM"
iat="$(kc_create_iat "$pf_url" "$KEYCLOAK_REALM")"

info "Creating Keycloak credential Secrets in namespace $DEMO_NS"
kubectl_ctx create namespace "$DEMO_NS" --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null
kubectl_ctx create secret generic keycloak-admin-creds -n "$DEMO_NS" \
  --from-literal=username="$KEYCLOAK_ADMIN" \
  --from-literal=password="$KEYCLOAK_ADMIN_PASSWORD" \
  --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null
kubectl_ctx create secret generic keycloak-dcr-iat -n "$DEMO_NS" \
  --from-literal=initialAccessToken="$iat" \
  --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null

pass "kind cluster '$CLUSTER_NAME' and in-cluster Keycloak ($IDP_NS) are ready"
