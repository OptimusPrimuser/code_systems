# Step 11: Cleanup & Next Steps

Remove the demo namespace, operator deployment, CRD, and `kind` cluster once you are done.

## Manual Cleanup Commands

```bash
kubectl --context kind-operator-tutorial delete namespace app-demo --ignore-not-found

cd app-operator
make undeploy ignore-not-found=true
make uninstall ignore-not-found=true

# If using Podman, export KIND_EXPERIMENTAL_PROVIDER=podman first:
kind delete cluster --name operator-tutorial
```

> **Podman note:** `cleanup.sh` and `test.sh` export `KIND_EXPERIMENTAL_PROVIDER=podman` automatically when Podman is selected; export it yourself if you run `kind delete cluster` by hand.

## Automated Cleanup & Verification

By default, `cleanup.sh` deletes the Kubernetes resources and the `kind` cluster while keeping your `app-operator/` code folder intact:

```bash
./steps/11-cleanup/cleanup.sh
./steps/11-cleanup/test.sh
```

Options:
- `--keep-project`: Keep `app-operator/` (this is the default).
- `--purge`: Also delete the generated project folder and `.tutorial.env` from disk.
- Common flags like `--cluster NAME`, `--dir PATH`, and `--container-tool TOOL` work here too (`./steps/11-cleanup/cleanup.sh --help`).

### Expected Output

```text
=== Step 11: Verifying Cleanup ===
[PASS] Kind cluster 'operator-tutorial' has been deleted

Summary: 1 passed, 0 failed
```

## Next Steps

Now that you've built and deployed a working operator, here are great topics to try next:

1. **Admission Webhooks (`kubebuilder create webhook`)**:
   - Check rules across multiple fields (things OpenAPI markers can't check) or fill in dynamic defaults when resources are created or updated.
2. **Finalizers**:
   - If your operator creates things outside Kubernetes (like cloud buckets or DNS records), add a finalizer (`controllerutil.AddFinalizer`) so Kubernetes waits until your cleanup finishes before deleting the CR.
3. **Multiple API Versions (`v1alpha1` -> `v1`)**:
   - Upgrade your CRD to a newer version and write a conversion webhook so older YAML files keep working.
4. **Operator Lifecycle Manager (OLM)**:
   - Bundle your operator into a catalog package for one-click installs and upgrades across clusters.
5. **Metrics & Alerts**:
   - Track reconcile counts and error rates with Prometheus metrics using `sigs.k8s.io/controller-runtime/pkg/metrics`.
