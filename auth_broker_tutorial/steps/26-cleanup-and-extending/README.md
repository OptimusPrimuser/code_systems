# Step 26: Cleanup & Adding a New Identity Provider

Congratulations—you built a unified **OAuth 2.0, OIDC, and SAML 2.0** control-plane broker in Go, exposed it as a CLI, and wrapped it in a production-patterned Kubernetes Operator!

## Cleanup

Tear down the `kind` cluster and local Keycloak container (pass `--purge` if you also want to delete your generated `<project-dir>` and `.tutorial.env`):

```bash
./steps/26-cleanup-and-extending/cleanup.sh
./steps/26-cleanup-and-extending/test.sh
```

## Extending the Broker with Another Provider (Okta, Auth0, Entra ID)

Because everything goes through `pkg/provider.Provider`, adding a new IdP takes four small steps:

1. Create `pkg/provider/<newidp>/<newidp>.go` implementing `provider.Provider` (returning `Capabilities` for the protocols that IdP supports).
2. Run `providertest.RunConformance(t, p)` in `<newidp>_test.go` (Step 06) to verify CRUD, updates, and `ErrNotFound` semantics match every other driver.
3. Register the new driver in `cmd/authbroker/main.go` (`reg.Register("<newidp>", ...)`).
4. Add `<newidp>` to `IdentityProviderSpec.Type`'s `+kubebuilder:validation:Enum` marker and `DefaultProviderBuilder.Build(...)`, then run `make generate manifests`.
