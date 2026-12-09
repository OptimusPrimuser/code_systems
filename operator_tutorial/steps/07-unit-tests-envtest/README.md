# Step 07: Unit & Integration Tests with envtest

In this step, **you** write controller tests in `<project-dir>/internal/controller/app_controller_test.go` using **envtest**, which starts a real local `kube-apiserver` and `etcd` without needing Docker, Podman, or a `kind` cluster.

## Key Ideas

### 1. What `envtest` Runs (and What It Skips)

In a real cluster (like `kind`), `kube-apiserver` and `etcd` only **store** objects, while separate Kubernetes worker programs (`kube-controller-manager`, `kube-scheduler`, `kubelet`) start Pods and clean up deleted owners. `envtest` launches just the compiled `kube-apiserver` and `etcd` binaries directly on your machine (no containers or VM) with your `App` CRD installed—none of the worker programs run:

| What happens | In a real cluster (`kind`) | In `envtest` |
| --- | --- | --- |
| Operator creates a `Deployment` (`replicas: 2`) | Kubernetes' **Deployment controller** creates a `ReplicaSet` → **scheduler** places Pods → **`kubelet`** starts nginx containers → `dep.Status.AvailableReplicas` becomes `2` → `App` becomes `Available=True`. | The `Deployment` is just saved in `etcd`. Nothing creates Pods or runs containers, so `dep.Status.AvailableReplicas` stays **`0`**, and your controller sets `Available=False` (`Progressing`). |
| You delete the `App` | Kubernetes' **Garbage Collector** reads the `OwnerReference` ("Property of this `App`") tag and deletes the `Deployment` and `Service` automatically. | **No Garbage Collector** runs, so the `App` is deleted while its `Deployment` and `Service` remain in `etcd` (live cleanup is tested against `kind` in Step 08). |

```mermaid
graph LR
  Test[go test Ginkgo] -->|calls Reconcile + k8sClient| Env[Local envtest: kube-apiserver + etcd + App CRD]
  Env -->|no kubelet| NoPod[No Pods start so Available stays False Progressing]
  Env -->|no GC controller| NoGC[Owned Deployment and Service stay after App delete]
```

### 2. How Kubebuilder Wires Ginkgo + `envtest`

New to Ginkgo and Gomega? Read [Ginkgo & Gomega Basics](GINKGO_GOMEGA.md) first for how `Describe`, `It`, lifecycle hooks, and `Expect` work in plain Go.

In your operator project, `internal/controller/suite_test.go` wires Kubernetes into that Ginkgo lifecycle:

- **`BeforeSuite`**: Starts `envtest` (`kube-apiserver` + `etcd` + your `App` CRD) once for the package and creates the shared `k8sClient` and `ctx`.
- **`AfterSuite`**: Shuts `envtest` down cleanly after all specs finish.
- **`BeforeEach` / `AfterEach`** (in `app_controller_test.go`): Creates or deletes test Kubernetes objects around each `It` block so tests stay isolated.

Using a made-up `ConfigMap` with `k8sClient` and `ctx`, a Kubernetes test block looks like:

```go
var _ = Describe("ConfigMap demo", func() {
    nn := types.NamespacedName{Name: "demo", Namespace: "default"}

    AfterEach(func() {
        cm := &corev1.ConfigMap{}
        if err := k8sClient.Get(ctx, nn, cm); err == nil {
            Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, cm))).To(Succeed())
        }
    })

    It("creates and reads a ConfigMap", func() {
        By("creating the ConfigMap")
        cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "demo", Namespace: "default"}}
        Expect(k8sClient.Create(ctx, cm)).To(Succeed())

        By("checking its name")
        fetched := &corev1.ConfigMap{}
        Expect(k8sClient.Get(ctx, nn, fetched)).To(Succeed())
        Expect(fetched.Name).To(Equal("demo"))
    })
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
