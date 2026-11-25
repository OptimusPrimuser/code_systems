# Step 09: Self-Healing & Drift Detection

A good operator keeps the cluster matching what the user asked for, even if someone changes or deletes a managed `Deployment` or `Service` by hand.

## Key Ideas

What happens if someone deletes or scales the managed `Deployment` or `Service` by hand?

In `SetupWithManager`, you registered `Owns(...)` watches for both child types:

```go
ctrl.NewControllerManagedBy(mgr).
    For(&webappv1alpha1.App{}).
    Owns(&appsv1.Deployment{}).
    Owns(&corev1.Service{}).
    Named("app").
    Complete(r)
```

Whenever an owned `Deployment` or `Service` changes or disappears, controller-runtime follows its `metadata.ownerReferences` back to the parent `App` and triggers `Reconcile()`, which restores the desired state via `controllerutil.CreateOrUpdate`:

```mermaid
graph TD
  Drift[Manual delete or scale of Deployment or Service] --> Watch[Owns watch sees change event]
  Watch --> Owner[Reads metadata.ownerReferences to find parent App]
  Owner --> Queue[Queues App for reconciliation]
  Queue --> Rec[Reconcile runs CreateOrUpdate]
  Rec --> Fixed[Restores desired state from App.Spec]
```

## Manual Commands

With `make run` running in another terminal and `app-sample` applied in `app-demo`:

```bash
# 1. Delete the Deployment and watch the operator recreate it
kubectl --context kind-operator-tutorial delete deployment app-sample -n app-demo
kubectl --context kind-operator-tutorial get deployments -n app-demo

# 2. Scale the Deployment by hand and watch it snap back to 2
kubectl --context kind-operator-tutorial scale deployment app-sample -n app-demo --replicas=5
kubectl --context kind-operator-tutorial get deployment app-sample -n app-demo

# 3. Delete the Service and watch the operator recreate it
kubectl --context kind-operator-tutorial delete service app-sample -n app-demo
kubectl --context kind-operator-tutorial get services -n app-demo
```

## Automated Verification

```bash
./steps/09-self-healing/test.sh
```

### Expected Output

```text
=== Step 09: Testing Self-Healing & Drift Correction ===
[PASS] Local manager is ready on :8081/healthz (PID ...)
[PASS] Deployment app-sample is created
[PASS] Service app-sample is created
[PASS] Deployment app-sample recreated after deletion (new UID)
[PASS] Deployment replicas self-healed back to 2
[PASS] Service app-sample recreated after deletion (new UID)

Summary: 6 passed, 0 failed
```
