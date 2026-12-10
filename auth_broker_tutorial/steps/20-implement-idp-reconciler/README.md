# Step 20: Implement `IdentityProviderReconciler`

In this step, **you** bridge your Phase 1 `pkg/provider` drivers into Kubernetes by building:
1. A **`ProviderBuilder`** factory (`<project-dir>/internal/controller/provider_factory.go`) that reads a `Secret` and constructs `keycloak`, `dcr`, or `inmemory`.
2. **`IdentityProviderReconciler`** (`<project-dir>/internal/controller/identityprovider_controller.go`) that checks IdP health via `Ping(ctx)` and updates `.status`.

## Key Ideas

### 1. Dependency Injection with `ProviderBuilder`

Giving both reconcilers a `ProviderBuilder` interface makes it effortless to run real `keycloak`/`dcr` drivers in production (`cmd/main.go`) while injecting a fast `inmemory` driver during `envtest` (Step 23):

```mermaid
graph LR
  Reconciler --> Builder[ProviderBuilder interface]
  Builder -->|Production main.go| Real[keycloak or dcr driver]
  Builder -->|Unit tests envtest| Mem[inmemory driver]
```

### 2. Reading Credentials Secrets & RBAC

Kubebuilder only grants permissions you declare with `+kubebuilder:rbac` markers. Since `DefaultProviderBuilder` reads `corev1.Secret` objects, add:

```go
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
```

## Your Task

### 1. Create `<project-dir>/internal/controller/provider_factory.go`

Define `ProviderBuilder` and `DefaultProviderBuilder`:
- Read `idp.Spec.CredentialsSecretRef` (if set) from `idp.Namespace`.
- Switch on `idp.Spec.Type`: `"keycloak"` (`keycloak.New`), `"dcr"` (`dcr.New`), or `"inmemory"` (`b.InMemory` if non-nil, else `inmemory.New()`).

### 2. Edit `<project-dir>/internal/controller/identityprovider_controller.go`

- Add `ProviderBuilder` field to `IdentityProviderReconciler`.
- Add `+kubebuilder:rbac` markers for `identityproviders`, `identityproviders/status`, `identityproviders/finalizers`, and core `secrets` (`get;list;watch`).
- In `Reconcile`: fetch `IdentityProvider`, build the driver, call `prov.Ping(ctx)`, set `ObservedGeneration`, `SupportedProtocols`, and the `Ready` condition via `meta.SetStatusCondition`, handle `apierrors.IsConflict`, and requeue every `60s` (or `15s` on failure).

### 3. Wire `DefaultProviderBuilder` in `<project-dir>/cmd/main.go`

Pass `ProviderBuilder: &controller.DefaultProviderBuilder{}` when registering `IdentityProviderReconciler` (and in Step 21 for `AuthClientReconciler`).

## Verification

```bash
cd <project-dir>
make manifests build
go vet ./...
cd -
./steps/20-implement-idp-reconciler/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase3/internal/controller/provider_factory.go`](../../solution/phase3/internal/controller/provider_factory.go), [`identityprovider_controller.go`](../../solution/phase3/internal/controller/identityprovider_controller.go), and [`cmd/main.go`](../../solution/phase3/cmd/main.go).
