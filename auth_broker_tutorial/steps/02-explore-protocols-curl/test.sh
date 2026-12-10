#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"

parse_common_args_strict "$@"

step_header "Step 02: Verifying OIDC, OAuth2 & SAML Endpoints with curl"

disc="$(curl -fsS "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/.well-known/openid-configuration")"
reg_ep="$(printf '%s' "$disc" | jq -r '.registration_endpoint // empty')"
tok_ep="$(printf '%s' "$disc" | jq -r '.token_endpoint // empty')"
if [[ -n "$reg_ep" && -n "$tok_ep" ]]; then
  pass "OIDC discovery returned registration_endpoint and token_endpoint"
else
  fail "OIDC discovery missing registration_endpoint or token_endpoint"
fi

saml_xml="$(curl -fsS "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/protocol/saml/descriptor")"
if [[ "$saml_xml" == *"EntityDescriptor"* && "$saml_xml" == *"IDPSSODescriptor"* ]]; then
  pass "SAML IdP descriptor XML contains EntityDescriptor and IDPSSODescriptor"
else
  fail "SAML IdP descriptor XML looks invalid"
fi

tok="$(kc_admin_token "$KEYCLOAK_URL")"
clients_count="$(curl -fsS -H "Authorization: Bearer ${tok}" "${KEYCLOAK_URL}/admin/realms/${KEYCLOAK_REALM}/clients" | jq 'length')"
if [[ "$clients_count" -ge 1 ]]; then
  pass "Admin REST API returned $clients_count built-in clients in '$KEYCLOAK_REALM'"
else
  fail "Admin REST API returned unexpected client list"
fi

summarize_tests
