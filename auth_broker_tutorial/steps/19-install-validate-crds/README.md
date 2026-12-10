# Step 19: Install & Validate CRDs

Install both generated CRDs into your `kind` cluster and verify that the Kubernetes API server accepts valid `IdentityProvider` + OAuth2/OIDC/SAML `AuthClient` manifests and rejects invalid ones via your CEL rules.

## Automated Setup & Verification

```bash
./steps/19-install-validate-crds/apply.sh
./steps/19-install-validate-crds/test.sh
```
