# Step 03: Create API & Controller Stub

Next, create your custom Kubernetes resource (`App`) and an empty controller for it using `kubebuilder create api`.

## Key Ideas

Adding a new Kubernetes resource happens in three steps:

1. **Define the type (GVK + CRD)**: Every Kubernetes type is identified by its **Group, Version, Kind** (`webapp.example.com` / `v1alpha1` / `App`). We use `webapp` instead of `apps` so it never clashes with Kubernetes' built-in `apps/v1` group (`Deployment`). A **CRD** (`apps.webapp.example.com`) registers this new type with the API server.
2. **Create instances (CR)**: A **CR (Custom Resource)** like `app-sample` is an actual `App` object you create with `kubectl apply` and store in `etcd`.
3. **React to changes (Controller)**: Your controller watches `App` objects (and resources they own) and runs `Reconcile()` whenever one is created, updated, or deleted.

```mermaid
graph TD
  CRD[CRD apps.webapp.example.com] -->|registers Group webapp.example.com Version v1alpha1 Kind App| API[Kubernetes API Server and etcd]
  User[User runs kubectl apply] -->|creates CR App app-sample| API
  API -->|watch event| Ctrl[App Controller Reconcile]
```

### Files Created

- `api/v1alpha1/app_types.go`: Go structs (`AppSpec`, `AppStatus`, `App`, `AppList`) that define the shape of an `App`.
- `internal/controller/app_controller.go`: Starter `AppReconciler` and `SetupWithManager`.
- `internal/controller/suite_test.go`: Test setup for `envtest`, giving you `k8sClient` and `ctx`.
- `config/samples/webapp_v1alpha1_app.yaml`: Example `App` YAML file.

## Manual Commands

```bash
cd app-operator
kubebuilder create api --group webapp --version v1alpha1 --kind App --resource --controller
make build
```

## Automated Setup & Verification

```bash
./steps/03-create-api/apply.sh
./steps/03-create-api/test.sh
```

### Expected Output

```text
=== Step 03: Verifying API & Controller Scaffold ===
[PASS] File exists: .../app-operator/api/v1alpha1/app_types.go
[PASS] File exists: .../app-operator/internal/controller/app_controller.go
[PASS] File exists: .../app-operator/internal/controller/suite_test.go
[PASS] File exists: .../app-operator/config/samples/webapp_v1alpha1_app.yaml
[PASS] File .../app-operator/PROJECT contains 'kind: App'
[PASS] make build succeeded

Summary: 6 passed, 0 failed
```
