#!/usr/bin/env bash
# Shared Keycloak helpers for auth_broker_tutorial steps.
# Expects common/lib.sh to already be sourced by the caller.

_kc_oidc_ok() {
  local base_url="$1"
  local realm="$2"
  curl -fsS "${base_url}/realms/${realm}/.well-known/openid-configuration" >/dev/null 2>&1
}

kc_wait_ready() {
  local base_url="$1"
  local realm="${2:-master}"
  wait_for 120 "Keycloak realm '$realm' OIDC discovery is ready at $base_url" _kc_oidc_ok "$base_url" "$realm"
}

kc_admin_token() {
  local base_url="$1"
  local resp tok
  resp="$(curl -fsS -X POST "${base_url}/realms/master/protocol/openid-connect/token" \
    -d "grant_type=password" \
    -d "client_id=admin-cli" \
    -d "username=${KEYCLOAK_ADMIN}" \
    -d "password=${KEYCLOAK_ADMIN_PASSWORD}")"
  tok="$(printf '%s' "$resp" | jq -r '.access_token // empty')"
  if [[ -z "$tok" ]]; then
    fail "Failed to obtain Keycloak admin token from $base_url"
  fi
  printf '%s\n' "$tok"
}

kc_ensure_realm() {
  local base_url="$1"
  local realm_json="$2"
  local tok realm_name code

  assert_file_exists "$realm_json"
  realm_name="$(jq -r '.realm' "$realm_json")"
  tok="$(kc_admin_token "$base_url")"

  code="$(curl -sS -o /dev/null -w '%{http_code}' \
    -H "Authorization: Bearer ${tok}" \
    "${base_url}/admin/realms/${realm_name}")"

  if [[ "$code" == "200" ]]; then
    pass "Keycloak realm '$realm_name' already exists"
    return 0
  fi

  info "Creating Keycloak realm '$realm_name' from $realm_json"
  code="$(curl -sS -o /dev/null -w '%{http_code}' -X POST \
    -H "Authorization: Bearer ${tok}" \
    -H "Content-Type: application/json" \
    -d @"$realm_json" \
    "${base_url}/admin/realms")"

  if [[ "$code" == "201" || "$code" == "204" || "$code" == "409" ]]; then
    pass "Keycloak realm '$realm_name' is ready (HTTP $code)"
  else
    fail "Failed to create Keycloak realm '$realm_name' (HTTP $code)"
  fi
}

kc_create_iat() {
  local base_url="$1"
  local realm="${2:-$KEYCLOAK_REALM}"
  local tok resp iat
  tok="$(kc_admin_token "$base_url")"
  resp="$(curl -fsS -X POST "${base_url}/admin/realms/${realm}/clients-initial-access" \
    -H "Authorization: Bearer ${tok}" \
    -H "Content-Type: application/json" \
    -d '{"count":100,"expiration":86400}')"
  iat="$(printf '%s' "$resp" | jq -r '.token // empty')"
  if [[ -z "$iat" ]]; then
    fail "Failed to mint DCR Initial Access Token in realm '$realm'"
  fi
  printf '%s\n' "$iat"
}

kc_client_exists() {
  local base_url="$1"
  local realm="$2"
  local client_id="$3"
  local tok count
  tok="$(kc_admin_token "$base_url")"
  count="$(curl -fsS -G "${base_url}/admin/realms/${realm}/clients" \
    --data-urlencode "clientId=${client_id}" \
    -H "Authorization: Bearer ${tok}" | jq 'length')"
  [[ "$count" -gt 0 ]]
}
