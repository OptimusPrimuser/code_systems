# Step 02: Explore OIDC, OAuth2 & SAML with `curl`

Before writing Go code, inspect the exact HTTP endpoints and payloads your broker will automate.

## Hands-On Exploration

### 1. OIDC / OAuth2 Discovery Document

Every OIDC provider publishes its endpoints in one JSON file. Run:

```bash
curl -s http://127.0.0.1:8080/realms/broker-demo/.well-known/openid-configuration | jq '{
  issuer,
  authorization_endpoint,
  token_endpoint,
  registration_endpoint,
  jwks_uri
}'
```

Notice **`registration_endpoint`**—that is where the `dcr` driver sends RFC 7591 `POST` requests.

### 2. SAML 2.0 IdP Metadata XML

Unlike OIDC's JSON discovery document, SAML 2.0 publishes an XML `<EntityDescriptor>` with the IdP's SSO URL, SLO URL, and signing certificate:

```bash
curl -s http://127.0.0.1:8080/realms/broker-demo/protocol/saml/descriptor | head -n 25
```

### 3. Admin Token & Initial Access Token (IAT)

Grab an admin token from the `master` realm, then mint a DCR Initial Access Token for `broker-demo`:

```bash
ADMIN_TOK=$(curl -s -X POST http://127.0.0.1:8080/realms/master/protocol/openid-connect/token \
  -d grant_type=password -d client_id=admin-cli -d username=admin -d password=admin | jq -r .access_token)

curl -s -X POST http://127.0.0.1:8080/admin/realms/broker-demo/clients-initial-access \
  -H "Authorization: Bearer $ADMIN_TOK" \
  -H "Content-Type: application/json" \
  -d '{"count":10,"expiration":3600}' | jq
```

## Verification

Run the check script to confirm all three protocol endpoints respond cleanly:

```bash
./steps/02-explore-protocols-curl/test.sh
```
