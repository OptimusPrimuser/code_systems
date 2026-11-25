# Step 05: Install CRD & Test API Validation

In this step, you install the `apps.webapp.example.com` CRD into your `kind` cluster and test that Kubernetes validates `App` objects, fills in defaults, and serves `kubectl explain`.

## Key Ideas

1. **Install the CRD (`make install`)**: Applies `config/crd` so the cluster learns about `apps.webapp.example.com`.
2. **Wait for `Established`**: This condition confirms the API server is ready to serve the new `App` endpoint.
3. **Automatic validation & defaulting**: Because of the OpenAPI rules you generated in Step 04, `kube-apiserver` itself rejects invalid fields (like `replicas: -1` or `image: ""`) and fills in omitted defaults (`replicas: 1`) before saving to `etcd`—even without a controller running yet.

```mermaid
graph TD
  Apply[kubectl apply App YAML] --> API[kube-apiserver checks CRD OpenAPI rules]
  API -->|invalid e.g. replicas -1| Rej[Rejected with error]
  API -->|missing optional field| Def[Fills default replicas 1] --> Etcd[Saved in etcd]
  API -->|valid| Etcd
```

## Manual Commands

```bash
kubectl config use-context kind-operator-tutorial
cd app-operator
make install

kubectl --context kind-operator-tutorial get crd apps.webapp.example.com
kubectl --context kind-operator-tutorial explain app.spec
```

Try dry-run validation against the API server:

```bash
kubectl --context kind-operator-tutorial create namespace app-demo
kubectl --context kind-operator-tutorial apply --dry-run=server -n app-demo -f ../solution/webapp_v1alpha1_app.yaml
kubectl --context kind-operator-tutorial apply --dry-run=server -n app-demo -f ../solution/invalid_app.yaml
```

Here are the two YAML files being tested:

- **Valid sample (`../solution/webapp_v1alpha1_app.yaml`)** — passes every schema rule:

  ```yaml
  apiVersion: webapp.example.com/v1alpha1
  kind: App
  metadata:
    labels:
      app.kubernetes.io/name: app-operator
      app.kubernetes.io/managed-by: kustomize
    name: app-sample
  spec:
    image: nginx:1.27
    replicas: 2
    port: 80
  ```

- **Invalid sample (`../solution/invalid_app.yaml`)** — rejected by the API server because `image: ""` violates `MinLength=1` and `replicas: -1` violates `Minimum=0`:

  ```yaml
  apiVersion: webapp.example.com/v1alpha1
  kind: App
  metadata:
    name: app-invalid
  spec:
    image: ""
    replicas: -1
  ```

## Automated Setup & Verification

```bash
./steps/05-install-crd/apply.sh
./steps/05-install-crd/test.sh
```

### Expected Output

```text
=== Step 05: Verifying Installed CRD & Schema Validation ===
[PASS] CRD apps.webapp.example.com exists
[PASS] CRD apps.webapp.example.com is Established
[PASS] Server dry-run accepted valid sample CR
[PASS] Server dry-run rejected invalid CR mentioning 'replicas'
[PASS] Defaulted spec.replicas == 1 when omitted (expected='1', actual='1')
[PASS] kubectl explain app.spec succeeded

Summary: 6 passed, 0 failed
```
