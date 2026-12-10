# Step 22: Finalizers, Cross-Resource Watches & Drift Resync

In `operator_tutorial`, `OwnerReferences` cleaned up Kubernetes `Deployment` and `Service` objects automatically. **Kubernetes garbage collection cannot delete clients inside Keycloak.** In this step, **you** add three production external-resource patterns to `<project-dir>/internal/controller/authclient_controller.go`.

## Key Ideas

### 1. Finalizers for External Cleanup

A **finalizer** (`identity.example.com/client-cleanup`) tells Kubernetes: *"When the user runs `kubectl delete authclient`, set `metadata.deletionTimestamp` instead of erasing the object right away, and wait until my controller removes the finalizer."*

```mermaid
graph LR
  Del[kubectl delete AuthClient] --> TS[Sets metadata.deletionTimestamp]
  TS --> Rec[Reconcile sees DeletionTimestamp non-zero]
  Rec --> KC[Call prov.DeleteClient in Keycloak]
  KC --> Rem[controllerutil.RemoveFinalizer and r.Update]
  Rem --> Gone[Kubernetes erases AuthClient and owned Secret]
```

For example, on an unrelated DNS record controller:

```go
if !record.DeletionTimestamp.IsZero() {
    if controllerutil.ContainsFinalizer(record, myFinalizer) {
        if err := dnsAPI.Delete(ctx, record.Status.ExternalID); err != nil {
            return ctrl.Result{}, err
        }
        controllerutil.RemoveFinalizer(record, myFinalizer)
        return ctrl.Result{}, r.Update(ctx, record)
    }
    return ctrl.Result{}, nil
}
```

### 2. Periodic Drift Resync (`RequeueAfter`)

Keycloak does not send webhook events into Kubernetes when an admin edits a client manually in the Keycloak UI. Returning `ctrl.Result{RequeueAfter: syncInterval}, nil` (parsed from `ac.Spec.SyncInterval`) makes the controller re-check the upstream client periodically and repair any drift.

### 3. Cross-Resource `Watches` (`IdentityProvider` -> `AuthClient`)

If an `IdentityProvider` changes URL or recovers from an outage, every `AuthClient` referencing it via `spec.providerRef` should reconcile promptly. Add `.Watches(&identityv1alpha1.IdentityProvider{}, handler.EnqueueRequestsFromMapFunc(...))` in `SetupWithManager`.

## Your Task

Update `<project-dir>/internal/controller/authclient_controller.go`:

1. Add `const authClientFinalizer = "identity.example.com/client-cleanup"`.
2. Ensure `controllerutil.AddFinalizer` runs on active `AuthClient`s; when `DeletionTimestamp` is non-zero, call `prov.DeleteClient(ctx, ac.Status.ClientID)` (ignoring `broker.ErrNotFound`), then `controllerutil.RemoveFinalizer` and `r.Update`.
3. Parse `ac.Spec.SyncInterval` and return `ctrl.Result{RequeueAfter: syncInterval}, nil` on successful sync.
4. In `SetupWithManager`, wire `.For(&identityv1alpha1.AuthClient{})`, `.Owns(&corev1.Secret{})`, and `.Watches(&identityv1alpha1.IdentityProvider{}, handler.EnqueueRequestsFromMapFunc(r.requestsForProvider))`.

## Verification

```bash
cd <project-dir>
make manifests build
go vet ./...
cd -
./steps/22-finalizers-watches-drift/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase3/internal/controller/authclient_controller.go`](../../solution/phase3/internal/controller/authclient_controller.go).
