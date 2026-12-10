#!/usr/bin/env bash
# Shared Kubernetes end-to-end verification for auth-broker-operator (used by steps 24 and 25).
# Expects common/lib.sh and common/keycloak.sh to already be sourced, and an active
# Keycloak reachable from both the operator (kc_operator_url) and the host shell (kc_host_url).

_authclient_ready() {
  local name="$1"
  local cond
  cond="$(kubectl_ctx get authclient "$name" -n "$DEMO_NS" -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' 2>/dev/null || true)"
  [[ "$cond" == "True" ]]
}

_idp_ready() {
  local name="$1"
  local cond
  cond="$(kubectl_ctx get identityprovider "$name" -n "$DEMO_NS" -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' 2>/dev/null || true)"
  [[ "$cond" == "True" ]]
}

_secret_exists() {
  local name="$1"
  kubectl_ctx get secret "$name" -n "$DEMO_NS" >/dev/null 2>&1
}

_authclient_gone() {
  local name="$1"
  ! kubectl_ctx get authclient "$name" -n "$DEMO_NS" >/dev/null 2>&1
}

_secret_gone() {
  local name="$1"
  ! kubectl_ctx get secret "$name" -n "$DEMO_NS" >/dev/null 2>&1
}

_cleanup_e2e_crs() {
  kubectl_ctx delete authclient --all -n "$DEMO_NS" --ignore-not-found --wait=true >/dev/null 2>&1 || true
  kubectl_ctx delete identityprovider --all -n "$DEMO_NS" --ignore-not-found --wait=true >/dev/null 2>&1 || true
}

run_operator_e2e() {
  local kc_operator_url="$1"
  local kc_host_url="$2"
  local check_drift="${3:-0}"

  info "Ensuring demo namespace $DEMO_NS exists"
  kubectl_ctx create namespace "$DEMO_NS" --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null

  _cleanup_e2e_crs

  info "Ensuring Keycloak admin Secret exists in $DEMO_NS"
  kubectl_ctx create secret generic keycloak-admin-creds -n "$DEMO_NS" \
    --from-literal=username="$KEYCLOAK_ADMIN" \
    --from-literal=password="$KEYCLOAK_ADMIN_PASSWORD" \
    --dry-run=client -o yaml | kubectl_ctx apply -f - >/dev/null

  info "Applying IdentityProvider (baseURL=$kc_operator_url)"
  sed "s|__KEYCLOAK_URL__|${kc_operator_url}|g" "$TUTORIAL_ROOT/solution/fixtures/idp_keycloak.yaml" | \
    kubectl_ctx apply -n "$DEMO_NS" -f - >/dev/null
  wait_for 60 "IdentityProvider keycloak-demo is Ready" _idp_ready keycloak-demo

  info "Applying OAuth2, OIDC, and SAML AuthClient CRs in $DEMO_NS"
  kubectl_ctx apply -n "$DEMO_NS" -f "$TUTORIAL_ROOT/solution/fixtures/authclient_oauth2.yaml" >/dev/null
  kubectl_ctx apply -n "$DEMO_NS" -f "$TUTORIAL_ROOT/solution/fixtures/authclient_oidc.yaml" >/dev/null
  kubectl_ctx apply -n "$DEMO_NS" -f "$TUTORIAL_ROOT/solution/fixtures/authclient_saml.yaml" >/dev/null

  wait_for 60 "AuthClient demo-oauth2 is Ready" _authclient_ready demo-oauth2
  wait_for 60 "AuthClient demo-oidc is Ready" _authclient_ready demo-oidc
  wait_for 60 "AuthClient demo-saml is Ready" _authclient_ready demo-saml

  wait_for 30 "Secret demo-oauth2-creds created" _secret_exists demo-oauth2-creds
  wait_for 30 "Secret demo-oidc-creds created" _secret_exists demo-oidc-creds
  wait_for 30 "Secret demo-saml-creds created" _secret_exists demo-saml-creds

  # Verify OAuth2 Secret credentials mint a real JWT from Keycloak
  local oauth_cid oauth_csec token_resp access_tok
  oauth_cid="$(kubectl_ctx get secret demo-oauth2-creds -n "$DEMO_NS" -o jsonpath='{.data.client_id}' | base64 -d)"
  oauth_csec="$(kubectl_ctx get secret demo-oauth2-creds -n "$DEMO_NS" -o jsonpath='{.data.client_secret}' | base64 -d)"
  assert_eq "demo-oauth2-client" "$oauth_cid" "OAuth2 Secret client_id matches"
  if [[ -z "$oauth_csec" ]]; then
    fail "OAuth2 Secret client_secret is empty"
  fi
  token_resp="$(curl -fsS -X POST "${kc_host_url}/realms/${KEYCLOAK_REALM}/protocol/openid-connect/token" \
    -d "grant_type=client_credentials" \
    -d "client_id=${oauth_cid}" \
    -d "client_secret=${oauth_csec}")"
  access_tok="$(printf '%s' "$token_resp" | jq -r '.access_token // empty')"
  if [[ -n "$access_tok" ]]; then
    pass "OAuth2 Secret credentials minted real Keycloak access_token"
  else
    fail "OAuth2 Secret credentials failed to mint Keycloak access_token"
  fi

  # Verify OIDC Secret has issuer + client_id + client_secret
  local oidc_cid oidc_issuer
  oidc_cid="$(kubectl_ctx get secret demo-oidc-creds -n "$DEMO_NS" -o jsonpath='{.data.client_id}' | base64 -d)"
  oidc_issuer="$(kubectl_ctx get secret demo-oidc-creds -n "$DEMO_NS" -o jsonpath='{.data.issuer_url}' | base64 -d)"
  assert_eq "demo-oidc-client" "$oidc_cid" "OIDC Secret client_id matches"
  if [[ "$oidc_issuer" == *"/realms/${KEYCLOAK_REALM}"* ]]; then
    pass "OIDC Secret contains realm issuer_url ($oidc_issuer)"
  else
    fail "OIDC Secret issuer_url unexpected: '$oidc_issuer'"
  fi

  # Verify SAML Secret contains IdP Metadata XML + SSO URL
  local saml_xml saml_sso
  saml_xml="$(kubectl_ctx get secret demo-saml-creds -n "$DEMO_NS" -o jsonpath='{.data.idp_metadata_xml}' | base64 -d)"
  saml_sso="$(kubectl_ctx get secret demo-saml-creds -n "$DEMO_NS" -o jsonpath='{.data.sso_url}' | base64 -d)"
  if [[ "$saml_xml" == *"EntityDescriptor"* && "$saml_xml" == *"IDPSSODescriptor"* ]]; then
    pass "SAML Secret contains valid IdP EntityDescriptor XML"
  else
    fail "SAML Secret idp_metadata_xml is missing EntityDescriptor/IDPSSODescriptor"
  fi
  if [[ "$saml_sso" == *"/protocol/saml"* ]]; then
    pass "SAML Secret contains sso_url ($saml_sso)"
  else
    fail "SAML Secret sso_url unexpected: '$saml_sso'"
  fi

  if [[ "$check_drift" == "1" ]]; then
    info "Testing external drift healing: mutating demo-oidc-client description directly in Keycloak"
    local tok kc_uuid patched_desc
    tok="$(kc_admin_token "$kc_host_url")"
    kc_uuid="$(curl -fsS -G "${kc_host_url}/admin/realms/${KEYCLOAK_REALM}/clients" \
      --data-urlencode "clientId=demo-oidc-client" \
      -H "Authorization: Bearer ${tok}" | jq -r '.[0].id')"
    curl -fsS -X PUT "${kc_host_url}/admin/realms/${KEYCLOAK_REALM}/clients/${kc_uuid}" \
      -H "Authorization: Bearer ${tok}" \
      -H "Content-Type: application/json" \
      -d '{"clientId":"demo-oidc-client","description":"tampered-by-hand","redirectUris":["http://localhost:9999/tampered"]}' >/dev/null

    _oidc_healed() {
      local redirects
      tok="$(kc_admin_token "$kc_host_url")"
      redirects="$(curl -fsS "${kc_host_url}/admin/realms/${KEYCLOAK_REALM}/clients/${kc_uuid}" \
        -H "Authorization: Bearer ${tok}" | jq -c '.redirectUris')"
      [[ "$redirects" == '["http://localhost:3000/callback"]' ]]
    }
    wait_for 30 "Operator healed drifted redirectUris in Keycloak" _oidc_healed
  fi

  info "Deleting AuthClient CRs and verifying finalizer + Secret cleanup"
  kubectl_ctx delete authclient demo-oauth2 demo-oidc demo-saml -n "$DEMO_NS" >/dev/null
  wait_for 45 "AuthClient demo-oauth2 deleted" _authclient_gone demo-oauth2
  wait_for 45 "AuthClient demo-oidc deleted" _authclient_gone demo-oidc
  wait_for 45 "AuthClient demo-saml deleted" _authclient_gone demo-saml
  wait_for 30 "Owned Secret demo-oauth2-creds garbage collected" _secret_gone demo-oauth2-creds

  local cid
  for cid in demo-oauth2-client demo-oidc-client "urn:example:demo-saml"; do
    if kc_client_exists "$kc_host_url" "$KEYCLOAK_REALM" "$cid"; then
      fail "Client '$cid' still exists in Keycloak after AuthClient deletion (finalizer failed)"
    else
      pass "Finalizer removed '$cid' from Keycloak"
    fi
  done

  kubectl_ctx delete identityprovider keycloak-demo -n "$DEMO_NS" --ignore-not-found >/dev/null
}
