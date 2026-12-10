# Step 21: Implement `AuthClientReconciler` (CRUD & Output `Secret`)

In this step, **you** write the core sync logic in `<project-dir>/internal/controller/authclient_controller.go` so each `AuthClient` CR creates or updates the client in the upstream `IdentityProvider` and writes credentials/metadata into an owned Kubernetes `Secret`.

## Key Ideas

### 1. Mapping `AuthClientSpec` -> `broker.ClientSpec`

Translate the Kubernetes CR fields into your Phase 1 `broker.ClientSpec` (defaulting `ClientName` to `ac.Name` if omitted) and check `prov.Capabilities().Supports(spec.Protocol)`.

### 2. Idempotent Create/Update + Owned Output `Secret`

```mermaid
graph LR
  AC[AuthClient CR] -->|1 build provider| Prov[Provider Driver]
  Prov -->|2 GetClient then Create or Update| IdP[Upstream IdP]
  IdP -->|3 ClientCredentials| Sec[CreateOrUpdate Secret with OwnerRef]
  Sec -->|4 update .status| AC
```

- Look up `lookupID` (`ac.Status.ClientID` if already created, otherwise `ac.Name` or `ac.Spec.SAML.EntityID`).
- If `prov.GetClient` returns `broker.ErrNotFound`, call `prov.CreateClient`. Otherwise compare specs and call `prov.UpdateClient` if anything differs.
- If the provider implements `broker.TokenAwareProvider` (`dcr`), restore `registration_access_token` / `registration_client_uri` from the existing output `Secret` before calling `GetClient`/`UpdateClient`.
- Write the returned credentials (`client_id`, `client_secret`, `issuer_url`, `token_endpoint`, `authorization_endpoint`, `jwks_uri`, `registration_client_uri`, `registration_access_token`, `idp_entity_id`, `sso_url`, `slo_url`, `idp_certificate_pem`, `idp_metadata_xml`) into `ac.Spec.OutputSecretName` using `controllerutil.CreateOrUpdate` + `controllerutil.SetControllerReference`.

## Your Task

Edit `<project-dir>/internal/controller/authclient_controller.go` and `<project-dir>/cmd/main.go`:

1. Add `ProviderBuilder` field to `AuthClientReconciler` and pass `&controller.DefaultProviderBuilder{}` in `cmd/main.go`.
2. Add `+kubebuilder:rbac` markers for:
   - `identity.example.com`: `authclients`, `authclients/status`, `authclients/finalizers`, and `identityproviders` (`get;list;watch`)
   - `""` (core): `secrets` (`get;list;watch;create;update;patch;delete`)
3. Implement `Reconcile` to resolve `IdentityProvider`, run `CreateClient`/`GetClient`/`UpdateClient`, `CreateOrUpdate` the output `Secret` with `SetControllerReference`, and update `Status.ClientID`, `Status.OutputSecretName`, `Status.ObservedGeneration`, and the `Ready` condition.

## Verification

```bash
cd <project-dir>
make manifests build
go vet ./...
cd -
./steps/21-implement-authclient-reconciler/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase3/internal/controller/authclient_controller.go`](../../solution/phase3/internal/controller/authclient_controller.go) and [`cmd/main.go`](../../solution/phase3/cmd/main.go).
