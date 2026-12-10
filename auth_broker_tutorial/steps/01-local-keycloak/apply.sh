#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"

parse_common_args_strict "$@"

step_header "Step 01: Starting Local Keycloak Container"

host_port="${KEYCLOAK_URL##*:}"
host_port="${host_port%%/*}"
if [[ ! "$host_port" =~ ^[0-9]+$ ]]; then
  host_port=8080
fi

if "$CONTAINER_TOOL" ps -a --format '{{.Names}}' | grep -Fxq "$KEYCLOAK_CONTAINER"; then
  if "$CONTAINER_TOOL" ps --format '{{.Names}}' | grep -Fxq "$KEYCLOAK_CONTAINER"; then
    info "Keycloak container '$KEYCLOAK_CONTAINER' is already running"
  else
    info "Starting existing Keycloak container '$KEYCLOAK_CONTAINER'"
    "$CONTAINER_TOOL" start "$KEYCLOAK_CONTAINER" >/dev/null
  fi
else
  info "Launching Keycloak container '$KEYCLOAK_CONTAINER' ($KEYCLOAK_IMAGE) on 127.0.0.1:${host_port}"
  "$CONTAINER_TOOL" run -d \
    --name "$KEYCLOAK_CONTAINER" \
    -p "127.0.0.1:${host_port}:8080" \
    -e KC_BOOTSTRAP_ADMIN_USERNAME="$KEYCLOAK_ADMIN" \
    -e KC_BOOTSTRAP_ADMIN_PASSWORD="$KEYCLOAK_ADMIN_PASSWORD" \
    "$KEYCLOAK_IMAGE" start-dev >/dev/null
fi

kc_wait_ready "$KEYCLOAK_URL" master
kc_ensure_realm "$KEYCLOAK_URL" "$TUTORIAL_ROOT/solution/keycloak/broker-demo-realm.json"
kc_wait_ready "$KEYCLOAK_URL" "$KEYCLOAK_REALM"

pass "Local Keycloak ready at $KEYCLOAK_URL (realm: $KEYCLOAK_REALM)"
