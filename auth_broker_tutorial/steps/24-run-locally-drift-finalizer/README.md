# Step 24: Run Locally & Verify Live Drift Healing + Finalizer Cleanup

Now run your compiled `bin/manager` binary locally on your workstation against the `kind` cluster and the in-cluster Keycloak from Step 15 (`port-forward`ed on `127.0.0.1:18080`).

## What `test.sh` Verifies Automatically

1. Builds `<project-dir>/bin/manager` and starts it via `start_local_manager`.
2. Applies `IdentityProvider` (`keycloak-demo`) and `AuthClient` CRs for **OAuth2**, **OIDC**, and **SAML 2.0**.
3. Proves the generated `demo-oauth2-creds` `Secret` actually mints a real JWT from Keycloak's `/protocol/openid-connect/token` endpoint.
4. Proves the generated `demo-saml-creds` `Secret` contains valid Keycloak IdP `EntityDescriptor` XML.
5. **External drift test**: Directly calls Keycloak's Admin REST API to tamper with `demo-oidc-client`'s `redirectUris`, then waits for your operator's `RequeueAfter` loop to heal Keycloak back to `http://localhost:3000/callback`.
6. **Finalizer cleanup test**: Deletes all three `AuthClient` CRs and verifies Keycloak has zero leftover clients.

## Verification

```bash
./steps/24-run-locally-drift-finalizer/test.sh
```
