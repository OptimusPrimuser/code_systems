# Step 06: Implement Reconciler & RBAC

In this step, **you** write the controller logic in `<project-dir>/internal/controller/app_controller.go` and regenerate the RBAC permissions from `+kubebuilder:rbac` markers.

## Key Ideas

### 1. The Reconcile Loop (Big Picture)

Each time `Reconcile` runs, it reads what the user wants (`App.Spec`), compares it to what's in the cluster, and fixes any differences—so running it twice gives the same result (idempotent):

```mermaid
graph LR
  Ev[Event for App Deployment or Service] --> Get[r.Get App]
  Get -->|not found| Stop[Stop with no error]
  Get -->|found| Dep[CreateOrUpdate Deployment with OwnerRef]
  Dep --> Svc[CreateOrUpdate Service with OwnerRef]
  Svc --> Stat[r.Status Update App]
  Stat -->|conflict| Requeue[RequeueAfter 1s]
  Stat -->|ok| Done[Done]
```

### 2. How `CreateOrUpdate` and the Mutate Function Work

1. You allocate an object with only `Name` and `Namespace` (never pass `nil`), plus a callback (`func() error { ... }`) called the **mutate function**. `CreateOrUpdate` reads `Name` and `Namespace` *before* calling your callback so it knows which object to look up (`Get`) in Kubernetes—like needing the filename before checking if a file exists.
2. `CreateOrUpdate` calls `Get` first. If the object already exists, `Get` **overwrites** your Go struct with the live object from Kubernetes (including server-assigned fields like `ResourceVersion`, `CreationTimestamp`, and `ClusterIP`).
3. Because `Get` overwrites the struct, anything you set *before* calling `CreateOrUpdate` gets wiped out. Setting your fields **inside** the mutate function ensures your edits run *after* `Get`, while preserving server-assigned fields—and if nothing changed, `CreateOrUpdate` skips the API write (`unchanged`).
4. **Go pointer rule**: Always mutate fields in place on the existing pointer (`dep.Spec... = ...`)—never reassign the variable (`dep = &appsv1.Deployment{...}`) inside the callback, because `CreateOrUpdate` still holds the original pointer.

```mermaid
graph LR
  Start[CreateOrUpdate called with Name and Namespace] --> Get[Client Get from Kubernetes]
  Get -->|not found| M1[Run mutate func on empty object]
  M1 --> Create[Client Create]
  Create --> R1[Return created]
  Get -->|found| Load[Load live object into struct]
  Load --> M2[Run mutate func to set desired fields]
  M2 --> Diff{Anything changed?}
  Diff -->|no| R2[Skip API call and return unchanged]
  Diff -->|yes| Upd[Client Update]
  Upd --> R3[Return updated]
```

Here is an example using a made-up CR (`widget`) that manages a `ConfigMap`:

```go
cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: widget.Name, Namespace: widget.Namespace}}
op, err := controllerutil.CreateOrUpdate(ctx, r.Client, cm, func() error {
    cm.Data = map[string]string{"mode": widget.Spec.Mode}
    return controllerutil.SetControllerReference(widget, cm, r.Scheme)
})
```

### 3. Ownership & Locked Fields

- **Auto-cleanup (`OwnerReferences`)**: Think of `controllerutil.SetControllerReference(app, obj, r.Scheme)` as putting a **"Property of this `App`"** tag on the `Deployment` and `Service`. When you delete the `App`, Kubernetes sees that tag and automatically deletes its `Deployment` and `Service`—no manual cleanup code needed.
- **Two fields Kubernetes locks after creation**: Because `CreateOrUpdate` runs on every update (not just the first create), be careful with two locked fields:
  - **`Deployment.Spec.Selector`**: Kubernetes forbids changing a Deployment's label selector once created. Only set it when the Deployment is brand new (`dep.CreationTimestamp.IsZero()`).
  - **`Service.Spec.ClusterIP`**: Kubernetes picks an internal IP for the Service when it is created. Don't set or clear `ClusterIP` in your code, or updates will fail.

### 4. Status Conditions (`meta.SetStatusCondition`)

`Conditions` are Kubernetes' standard "status indicator lights" (read by commands like `kubectl wait --for=condition=...`). Use `meta.SetStatusCondition` instead of `append`—it updates the matching condition in place without duplicates and only updates `LastTransitionTime` when `Status` actually flips. Setting `ObservedGeneration` lets users see which `.spec` version (`generation`) the status reflects.

Because `meta.SetStatusCondition` only edits the struct in memory, you must save it using `r.Status().Update(...)`—not `r.Update(...)`, since `+kubebuilder:subresource:status` causes `r.Update(...)` to silently ignore `.status` and only `/status` persists it:

```go
meta.SetStatusCondition(&widget.Status.Conditions, metav1.Condition{
    Type:               "Ready",
    Status:             metav1.ConditionTrue,
    ObservedGeneration: widget.Generation,
    Reason:             "Synced",
    Message:            "ConfigMap is up to date",
})
if err := r.Status().Update(ctx, widget); err != nil {
    if apierrors.IsConflict(err) {
        return ctrl.Result{RequeueAfter: time.Second}, nil
    }
    return ctrl.Result{}, err
}
```

### 5. Watches (`Owns`) & Permissions (RBAC)

- **Watching owned resources (`Owns()`)**: Adding `Owns(&appsv1.Deployment{})` and `Owns(&corev1.Service{})` triggers `Reconcile` whenever someone edits or deletes a managed child resource.
- **RBAC markers**: `+kubebuilder:rbac` comments tell `make manifests` what permissions to generate in `config/rbac/role.yaml`:

```go
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update
```

## Your Task

Edit `<project-dir>/internal/controller/app_controller.go`:

### 1. Add `+kubebuilder:rbac` Markers

Right above `Reconcile`, declare permissions for everything your operator touches:

| API Group | Resources | Verbs |
| --- | --- | --- |
| `webapp.example.com` | `apps` | `get;list;watch;create;update;patch;delete` |
| `webapp.example.com` | `apps/status` | `get;update;patch` |
| `webapp.example.com` | `apps/finalizers` | `update` |
| `apps` | `deployments` | `get;list;watch;create;update;patch;delete` |
| `""` (core) | `services` | `get;list;watch;create;update;patch;delete` |
| `""` (core) | `events` | `create;patch` |

What the three `apps` resources mean:
- **`apps`**: Your custom `App` objects (the plural, lowercase API name).
- **`apps/status`**: The `/status` write-slot needed for `r.Status().Update(...)`.
- **`apps/finalizers`**: A finalizer is a *"don't delete yet"* lock used when cleanup must finish before deletion. Even without custom finalizers, `controllerutil.SetControllerReference` sets `blockOwnerDeletion: true` on child objects (telling foreground deletes to wait until owned children finish deleting first), and Kubernetes requires `update` permission on `apps/finalizers` to allow setting it.

Remember to run `make manifests` afterward so `config/rbac/role.yaml` gets updated.

### 2. Write `Reconcile(ctx context.Context, req ctrl.Request)`

Follow this checklist:

1. **Fetch the `App`**:
   - Create `app := &webappv1alpha1.App{}` and call `r.Get(ctx, req.NamespacedName, app)`.
   - Return `ctrl.Result{}, client.IgnoreNotFound(err)` on error so deleted `App`s don't trigger retries.
2. **Build labels & read spec values**:
   - Build a **new local map** for labels (e.g. `app.kubernetes.io/name: app.Name` and `app.kubernetes.io/managed-by: "app-operator"`)—don't mutate `app.Labels`, which can be `nil`.
   - Use `app.Spec.Replicas` and `app.Spec.Port` directly (Kubernetes fills in `+kubebuilder:default=1` and `+kubebuilder:default=80` from your CRD before `Reconcile()` runs—don't duplicate defaults in Go). If `app.Spec.Replicas == nil`, return an error instead of inventing a second default.
3. **Create or update the `appsv1.Deployment`** (same `Name` and `Namespace` as `app`) using `controllerutil.CreateOrUpdate`:
   - Set `dep.Spec.Selector` (`MatchLabels: labels`) **only** when `dep.CreationTimestamp.IsZero()`.
   - Always set `dep.Labels`, `dep.Spec.Replicas` (`app.Spec.Replicas`), `dep.Spec.Template.Labels`, and one container named `"app"` with `Image: app.Spec.Image` and `ContainerPort: app.Spec.Port`.
   - Call `controllerutil.SetControllerReference(app, dep, r.Scheme)`.
   - Log the result using `log.FromContext(ctx)`.
4. **Create or update the `corev1.Service`** (same `Name` and `Namespace` as `app`) using `controllerutil.CreateOrUpdate`:
   - Set `svc.Labels`, `svc.Spec.Selector = labels`, and `svc.Spec.Ports` mapping `Port: app.Spec.Port` to `TargetPort: intstr.FromInt32(app.Spec.Port)` (`Protocol: corev1.ProtocolTCP`).
   - Do **not** overwrite `svc.Spec.ClusterIP`.
   - Call `controllerutil.SetControllerReference(app, svc, r.Scheme)`.
   - Log the result.
5. **Update `App.Status`**:
   - Copy `dep.Status.AvailableReplicas` into `app.Status.AvailableReplicas`.
   - Update condition `Type: "Available"` using `meta.SetStatusCondition`:
     - `Status: metav1.ConditionTrue`, `Reason: "AllReplicasAvailable"` when `dep.Status.AvailableReplicas == *app.Spec.Replicas`
     - Otherwise `Status: metav1.ConditionFalse`, `Reason: "Progressing"`
     - Include `ObservedGeneration: app.Generation`.
   - Call `r.Status().Update(ctx, app)`. If Kubernetes says the object changed while you were updating it (`apierrors.IsConflict(err)`), ask to retry in 1 second (`ctrl.Result{RequeueAfter: time.Second}, nil`).

### 3. Watch Owned Objects in `SetupWithManager`

Use `ctrl.NewControllerManagedBy(mgr)` with:
- `.For(&webappv1alpha1.App{})`
- `.Owns(&appsv1.Deployment{})`
- `.Owns(&corev1.Service{})`
- `.Named("app")`

### Helpful Imports

- `appsv1 "k8s.io/api/apps/v1"`
- `corev1 "k8s.io/api/core/v1"`
- `apierrors "k8s.io/apimachinery/pkg/api/errors"`
- `"k8s.io/apimachinery/pkg/api/meta"`
- `"k8s.io/apimachinery/pkg/util/intstr"`
- `"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"`
- In Kubebuilder v4, `logf "sigs.k8s.io/controller-runtime/pkg/log"` (or `log`) gives `FromContext(ctx)`.
- Run `go mod tidy` if Go complains about new imports.

## Verification

```bash
cd <project-dir>
make manifests build
go vet ./...
cd -
./steps/06-implement-reconciler/test.sh
```

### Expected Output

```text
=== Step 06: Verifying Reconciler Implementation & RBAC ===
[PASS] make build succeeded
[PASS] go vet ./... succeeded
[PASS] File .../config/rbac/role.yaml contains 'deployments'
[PASS] File .../config/rbac/role.yaml contains 'services'
[PASS] File .../internal/controller/app_controller.go contains 'SetControllerReference'
[PASS] File .../internal/controller/app_controller.go contains 'Owns('

Summary: 6 passed, 0 failed
```

> **Stuck?** Check the optional spoiler in [`solution/app_controller.go`](../../solution/app_controller.go). (If you picked a custom `--repo`, update the `example.com/app-operator/api/v1alpha1` import path to match your Go module.)
