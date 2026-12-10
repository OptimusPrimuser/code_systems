#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../../common/lib.sh
source "$SCRIPT_DIR/../../common/lib.sh"
# shellcheck source=../../common/keycloak.sh
source "$SCRIPT_DIR/../../common/keycloak.sh"

parse_common_args_strict "$@"

step_header "Step 14: Phase 1 & 2 End-to-End CLI Verification"

require_go_project
assert_file_exists "$PROJECT_DIR/bin/authbroker"
kc_wait_ready "$KEYCLOAK_URL" "$KEYCLOAK_REALM"

CLI="$PROJECT_DIR/bin/authbroker"
STATE_TMP="$(mktemp /tmp/authbroker-e2e-state.XXXXXX)"
trap 'rm -f "$STATE_TMP"' EXIT

# Clean any leftovers from previous interrupted runs
for old_id in cli-oauth2-app cli-oidc-app "urn:example:cli-saml-app"; do
  "$CLI" client delete --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --id "$old_id" >/dev/null 2>&1 || true
done

# 1. OAuth2 CRUD + real token exchange
info "Testing OAuth2 CRUD + real token exchange via keycloak provider"
oauth_rec="$("$CLI" client create --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --file "$TUTORIAL_ROOT/solution/fixtures/oauth2_client.json")"
oauth_id="$(printf '%s' "$oauth_rec" | jq -r '.id')"
oauth_sec="$(printf '%s' "$oauth_rec" | jq -r '.credentials.clientSecret')"
assert_eq "cli-oauth2-app" "$oauth_id" "Created OAuth2 client ID"

tok_resp="$(curl -fsS -X POST "${KEYCLOAK_URL}/realms/${KEYCLOAK_REALM}/protocol/openid-connect/token" \
  -d "grant_type=client_credentials" \
  -d "client_id=${oauth_id}" \
  -d "client_secret=${oauth_sec}")"
access_tok="$(printf '%s' "$tok_resp" | jq -r '.access_token // empty')"
if [[ -n "$access_tok" ]]; then
  pass "Provisioned OAuth2 client minted a real Keycloak JWT"
else
  fail "OAuth2 client failed to mint token from Keycloak"
fi
"$CLI" client delete --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --id "$oauth_id" >/dev/null
pass "Deleted OAuth2 client"

# 2. OIDC CRUD
info "Testing OIDC CRUD via keycloak provider"
oidc_rec="$("$CLI" client create --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --file "$TUTORIAL_ROOT/solution/fixtures/oidc_client.json")"
oidc_id="$(printf '%s' "$oidc_rec" | jq -r '.id')"
assert_eq "cli-oidc-app" "$oidc_id" "Created OIDC client ID"
upd_rec="$("$CLI" client update --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --id "$oidc_id" --file "$TUTORIAL_ROOT/solution/fixtures/oidc_client_update.json")"
upd_uri="$(printf '%s' "$upd_rec" | jq -r '.spec.oidc.redirectURIs[0]')"
assert_eq "http://localhost:3000/v2/callback" "$upd_uri" "Updated OIDC redirectURI"
"$CLI" client delete --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --id "$oidc_id" >/dev/null
pass "Deleted OIDC client"

# 3. SAML 2.0 CRUD
info "Testing SAML 2.0 CRUD via keycloak provider"
saml_rec="$("$CLI" client create --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --file "$TUTORIAL_ROOT/solution/fixtures/saml_client.json")"
saml_id="$(printf '%s' "$saml_rec" | jq -r '.id')"
saml_xml="$(printf '%s' "$saml_rec" | jq -r '.credentials.idpMetadataXML')"
assert_eq "urn:example:cli-saml-app" "$saml_id" "Created SAML client ID"
if [[ "$saml_xml" == *"EntityDescriptor"* && "$saml_xml" == *"IDPSSODescriptor"* ]]; then
  pass "Keycloak SAML client returned IdP Metadata XML"
else
  fail "SAML IdP Metadata XML missing expected tags"
fi
"$CLI" client delete --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --id "$saml_id" >/dev/null
pass "Deleted SAML client"

# 4. DCR cross-invocation CRUD with StateStore
info "Testing DCR CRUD + StateStore persistence across CLI invocations"
iat="$(kc_create_iat "$KEYCLOAK_URL" "$KEYCLOAK_REALM")"
dcr_rec="$("$CLI" client create --provider dcr --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --iat "$iat" --state-file "$STATE_TMP" --file "$TUTORIAL_ROOT/solution/fixtures/oidc_client.json")"
dcr_id="$(printf '%s' "$dcr_rec" | jq -r '.id')"
if [[ -n "$dcr_id" ]]; then
  pass "DCR created client '$dcr_id'"
else
  fail "DCR failed to return client ID"
fi
dcr_get="$("$CLI" client get --provider dcr --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --state-file "$STATE_TMP" --id "$dcr_id")"
assert_eq "$dcr_id" "$(printf '%s' "$dcr_get" | jq -r '.id')" "DCR GetClient succeeded across CLI invocations"
"$CLI" client update --provider dcr --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --state-file "$STATE_TMP" --id "$dcr_id" --file "$TUTORIAL_ROOT/solution/fixtures/oidc_client_update.json" >/dev/null
pass "DCR UpdateClient succeeded"
"$CLI" client delete --provider dcr --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --state-file "$STATE_TMP" --id "$dcr_id" >/dev/null
pass "DCR DeleteClient succeeded"

# 5. Invalid spec rejection
if "$CLI" client create --provider keycloak --base-url "$KEYCLOAK_URL" --realm "$KEYCLOAK_REALM" --file "$TUTORIAL_ROOT/solution/fixtures/invalid_client.json" >/dev/null 2>&1; then
  fail "Expected invalid_client.json to be rejected"
else
  pass "Invalid client spec rejected by CLI"
fi

summarize_tests
