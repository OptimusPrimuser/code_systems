# Step 23: Unit & Integration Tests with `envtest`

In this step, **you** write fast, offline Kubernetes integration tests under `<project-dir>/internal/controller/` using `envtest` (real `kube-apiserver` + `etcd`) combined with the **`inmemory`** provider from Phase 1.

## Key Ideas

### 1. Why Inject `inmemory` into `envtest`?

Running `envtest` tests against a real Keycloak container would be slow and fragile in CI. Because both reconcilers accept `ProviderBuilder`, you pass `&DefaultProviderBuilder{InMemory: mem}` in your test—giving you real Kubernetes CRD validation, `Secret` creation, `OwnerReferences`, and finalizer behavior in under 5 seconds!

> Need a refresher on Ginkgo & Gomega syntax? See [`GINKGO_GOMEGA.md`](../../../operator_tutorial/steps/07-unit-tests-envtest/GINKGO_GOMEGA.md) in the prerequisite tutorial.

## Your Task

Add Ginkgo/Gomega tests in `<project-dir>/internal/controller/controller_test.go` (or the scaffolded `*_test.go` files) verifying:

1. Reconciling an `IdentityProvider` (`type: inmemory`) sets its `Ready` condition to `True`.
2. Reconciling an OIDC `AuthClient` adds the finalizer, creates the client in `mem`, writes `client_id` + `client_secret` to the output `Secret`, and sets `AuthClient.Status.Ready = True`.
3. Manually altering the client inside `mem` (simulating upstream drift) and re-running `Reconcile` restores the desired `RedirectURIs`.
4. Deleting the `AuthClient` CR and reconciling until `NotFound` removes the client from `mem` (`broker.ErrNotFound`).

## Verification

```bash
cd <project-dir>
make test
cd -
./steps/23-envtest-unit-tests/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase3/internal/controller/controller_test.go`](../../solution/phase3/internal/controller/controller_test.go).
