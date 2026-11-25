# Step 07: Unit & Integration Tests with envtest

In this step, **you** write controller tests in `<project-dir>/internal/controller/app_controller_test.go` using **envtest**, which starts a real local `kube-apiserver` and `etcd` without needing Docker, Podman, or a `kind` cluster.

## Key Ideas

### 1. What `envtest` Runs (and What It Skips)

- **What runs**: A real local `kube-apiserver` and `etcd` with your CRD already installed by `internal/controller/suite_test.go`.
- **What does NOT run**: There is **no `kubelet`**, no containers, and no built-in Kubernetes controllers (no Deployment controller or garbage collector). Because no Pods start, `Available` stays `False` (`Progressing`), and deleting an `App` does not auto-delete its `Deployment` or `Service` (we test live cleanup against `kind` in Step 08).

```mermaid
graph LR
  Test[go test Ginkgo] -->|calls Reconcile + k8sClient| Env[Local envtest: kube-apiserver + etcd + App CRD]
  Env -->|no kubelet| NoPod[No Pods start so Available stays False Progressing]
  Env -->|no GC controller| NoGC[Owned Deployment and Service stay after App delete]
```

### 2. Writing Tests with Ginkgo & Gomega

`suite_test.go` provides package-level `k8sClient` and `ctx` connected to `envtest`. Using an unrelated `ConfigMap`, a test looks like:

```go
It("creates a ConfigMap", func() {
    cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"}}
    Expect(k8sClient.Create(ctx, cm)).To(Succeed())

    fetched := &corev1.ConfigMap{}
    Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "demo", Namespace: "default"}, fetched)).To(Succeed())
})
```

## Your Task

Edit `<project-dir>/internal/controller/app_controller_test.go` inside `Describe("App Controller", ...)` using `k8sClient` and `ctx`:

1. **Test creating and updating an `App`**:
   - Create an `App` (for example `test-app` in namespace `default`, image `nginx:1.27`, replicas `2`, port `8080`).
   - Create `&AppReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}` and call `Reconcile(ctx, reconcile.Request{NamespacedName: nn})`.
   - Check that:
     - `appsv1.Deployment` exists with `replicas == 2`, image `nginx:1.27`, container port `8080`, and a controller `OwnerReference` pointing to the `App` (`metav1.GetControllerOf(dep)`).
     - `corev1.Service` exists on port `8080`.
     - `App` status has condition `"Available"` set to `metav1.ConditionFalse` with reason `"Progressing"` (`meta.FindStatusCondition`).
   - Update the `App` spec (`replicas = 4`, `image = "nginx:1.27-alpine"`), call `Reconcile` again, and check that the `Deployment` updated.
2. **Test a missing `App`**:
   - Call `Reconcile` for a `NamespacedName` that doesn't exist and check that it returns no error.
3. **Clean up (`AfterEach`)**:
   - Delete `test-app` if it exists (using `client.IgnoreNotFound`).

## Hints

- Look at `internal/controller/suite_test.go` to see how `ctx` and `k8sClient` are declared in package `controller`.
- Fetch a fresh copy of `App` (`k8sClient.Get`) before updating its spec so `ResourceVersion` matches after status changes.
- `metav1.GetControllerOf(dep)` returns `*metav1.OwnerReference` (check `Kind == "App"` and `Name == appName`).
- On the first run, `make test` downloads `setup-envtest` and Kubernetes binaries, which requires internet access.

## Verification

```bash
cd <project-dir>
make test
cd -
./steps/07-unit-tests-envtest/test.sh
```

### Expected Output

```text
=== Step 07: Running envtest Controller Suite ===
[PASS] File exists: .../internal/controller/app_controller_test.go
[PASS] File .../internal/controller/app_controller_test.go contains 'Deployment'
[PASS] File .../internal/controller/app_controller_test.go contains 'Service'
[PASS] make test passed

Summary: 4 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/app_controller_test.go`](../../solution/app_controller_test.go). (If you picked a custom `--repo`, update the `example.com/app-operator/api/v1alpha1` import path.)
