# Step 14: Phase 1 End-to-End Verification (OAuth2, OIDC & SAML)

Before moving to Kubernetes, prove your standalone **`authbroker`** CLI works end-to-end against local Keycloak across **all three protocols** and **both real drivers** (`keycloak` and `dcr`):

1. **OAuth 2.0 (`keycloak`)**: Create `cli-oauth2-app`, grab its `client_id` + `client_secret`, and exchange them at Keycloak's `/protocol/openid-connect/token` endpoint for a real JWT `access_token`.
2. **OIDC (`keycloak`)**: Create `cli-oidc-app`, update its redirect URI, verify `list`, and delete it.
3. **SAML 2.0 (`keycloak`)**: Create `cli-saml-app`, verify the returned `idpMetadataXML` + `ssoURL`, and delete it.
4. **OIDC via `dcr` (RFC 7591/7592)**: Create an OIDC client using an Initial Access Token, read it back in a second CLI process (proving `StateStore` token persistence works), update it, and delete it.
5. **Negative test**: Confirm `solution/fixtures/invalid_client.json` is rejected with a non-zero exit code.

## Verification

```bash
./steps/14-phase1-e2e-verification/test.sh
```
