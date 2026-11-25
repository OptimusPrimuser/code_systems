# Step 08: Run Locally Against kind

Before building a container image, the fastest way to test your operator is to run it straight from your machine against the `kind` cluster.

## Key Ideas

1. **Out-of-cluster manager**: `make run` (or `./bin/manager`) runs on your workstation and uses your local `kubeconfig` to talk to `kind`, letting you edit and test without rebuilding container images.
2. **Health check**: Your manager exposes `http://127.0.0.1:8081/healthz` so scripts know when it is ready.

```mermaid
graph LR
  Mgr[Your Machine: bin/manager :8081/healthz] <-->|kubeconfig| API[kind Cluster: kube-apiserver]
  API -->|creates| Res[Deployment and Service]
  Res -->|kubelet starts| Pods[nginx Pods]
  Pods -->|ready| Stat[App Status Available=True]
```

3. **Why `test.sh` runs `bin/manager` instead of `make run`**: `make run` launches `go run`, which spawns a child process that can stay orphaned if `make` is killed. Running `bin/manager` directly lets `trap` stop it cleanly on exit.

## Manual Commands

In **Terminal 1**, install the CRD and start the operator:

```bash
cd app-operator
make install
make run
```

In **Terminal 2**, create the sample `App` and watch what your operator builds:

```bash
kubectl --context kind-operator-tutorial create namespace app-demo
kubectl --context kind-operator-tutorial apply -n app-demo -f config/samples/webapp_v1alpha1_app.yaml

kubectl --context kind-operator-tutorial get apps,deployments,services,pods -n app-demo
kubectl --context kind-operator-tutorial scale app app-sample -n app-demo --replicas=3
kubectl --context kind-operator-tutorial delete app app-sample -n app-demo
```

Press `Ctrl+C` in Terminal 1 to stop `make run` when you're done.

## Automated Verification

`test.sh` runs `make install build`, starts `bin/manager` in the background, waits for `:8081/healthz`, runs the full end-to-end checks (`common/e2e.sh`), and stops the manager on exit:

```bash
./steps/08-run-locally/test.sh
```

### Expected Output

```text
=== Step 08: Running Operator Locally Against kind ===
[PASS] Local manager is ready on :8081/healthz (PID ...)
[PASS] Applied App/app-sample in app-demo
[PASS] Deployment app-sample is created
[PASS] Service app-sample is created
[PASS] Deployment ownerReference kind is App (expected='App', actual='App')
[PASS] Deployment ownerReference name is app-sample (expected='app-sample', actual='app-sample')
[PASS] Deployment app-sample rolled out successfully
[PASS] App status shows availableReplicas=2 and Available=True
[PASS] kubectl scale app app-sample --replicas=3 succeeded
[PASS] Deployment replicas updated to 3
[PASS] Deployment image updated to nginx:1.27-alpine
[PASS] Deployment app-sample is garbage collected
[PASS] Service app-sample is garbage collected

Summary: 14 passed, 0 failed
```
