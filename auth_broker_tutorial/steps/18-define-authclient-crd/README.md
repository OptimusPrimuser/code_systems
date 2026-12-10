# Step 18: Define `AuthClient` CRD Types & Validation

In this step, **you** edit `<project-dir>/api/v1alpha1/authclient_types.go` so users can declare OAuth2, OIDC, or SAML clients in YAML and receive credentials in a Kubernetes `Secret`.

## Key Ideas

### 1. Enforcing Protocol-to-Block Mutual Exclusion with CEL

Just like `ClientSpec.Validate()` in Phase 1 checked that `protocol: saml` only sets the `saml` block, CEL rules on `AuthClientSpec` push that check into the **Kubernetes API server** so invalid YAML is rejected immediately at `kubectl apply` time.

### 2. Never Store Secrets in `.status`

`AuthClientStatus` is readable by anyone with `get authclients` permission and stored unencrypted in many etcd backups. Store only `ClientID`, `OutputSecretName`, `ObservedGeneration`, and `Conditions` in `.status`—keep `client_secret`, registration tokens, and private keys strictly inside the output `Secret`.

## Your Task

Edit `<project-dir>/api/v1alpha1/authclient_types.go`:

1. Define nested protocol structs:
   - `OAuth2ClientSpec` (`RedirectURIs`, `GrantTypes`, `Scopes`, `PublicClient`)
   - `OIDCClientSpec` (`RedirectURIs`, `PostLogoutURIs`, `GrantTypes`, `Scopes`, `PublicClient`, `IDTokenSignedRespAlg`)
   - `SAMLClientSpec` (required `EntityID` + `ACSURL` with `MinLength=1`, optional `SLOURL`, `NameIDFormat`, `CertificatePEM`)
2. Define `AuthClientSpec`:
   - `ProviderRef string` (`MinLength=1`)
   - `Protocol string` (`+kubebuilder:validation:Enum=oauth2;oidc;saml`)
   - `ClientName string` (`+optional`)
   - `Description string` (`+optional`)
   - `OutputSecretName string` (`MinLength=1`)
   - `SyncInterval string` (`+optional`, `+kubebuilder:default="15s"`)
   - `*OAuth2`, `*OIDC`, `*SAML` (`+optional`)
   - Add three `+kubebuilder:validation:XValidation` rules requiring the matching protocol block and forbidding the other two.
3. Define `AuthClientStatus` (`ClientID`, `OutputSecretName`, `ObservedGeneration`, `Conditions`) and add `+kubebuilder:subresource:status` + print columns (`Protocol`, `ClientID`, `Secret`, `Ready`, `Age`) on `AuthClient`.

## Verification

```bash
cd <project-dir>
make generate manifests
cd -
./steps/18-define-authclient-crd/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase3/api/v1alpha1/authclient_types.go`](../../solution/phase3/api/v1alpha1/authclient_types.go).
