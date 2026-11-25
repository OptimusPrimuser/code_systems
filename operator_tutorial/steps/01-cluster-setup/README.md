# Step 01: Kind Cluster Setup

We use **kind** (Kubernetes IN Docker/containers) to start a local Kubernetes cluster named `operator-tutorial`.

## Key Ideas

1. **A disposable cluster (`kind`)**: `kind` runs a full Kubernetes node (API server, `etcd`, and `kubelet`) inside a single Docker or Podman container on your machine, so you can test and reset without touching cloud resources.
2. **A dedicated context (`kind-operator-tutorial`)**: Creating the cluster adds `kind-operator-tutorial` to your kubeconfig. Every script passes `--context kind-operator-tutorial` so your other clusters stay untouched.

```mermaid
graph TD
  K[kubectl context kind-operator-tutorial] -->|talks to| N[Docker or Podman container: kind node]
  N --> API[kube-apiserver]
  N --> ETCD[etcd]
  N --> KUB[kubelet runs Pods]
```

## Manual Commands

Create the cluster:

```bash
kind create cluster --name operator-tutorial
```

### Using Podman

If you use Podman instead of Docker, export this variable before running any `kind` command by hand (our scripts set it for you automatically):

```bash
export KIND_EXPERIMENTAL_PROVIDER=podman
kind create cluster --name operator-tutorial
```

If you run **rootless Podman**, `kind` needs **cgroup v2** with controller delegation enabled (see the [kind rootless guide](https://kind.sigs.k8s.io/docs/user/rootless/)). If `kind create cluster` fails with a cgroup error, run it inside a delegated systemd scope:

```bash
systemd-run --user --scope --property=Delegate=yes kind create cluster --name operator-tutorial
```

Check that the cluster and node are ready:

```bash
kubectl --context kind-operator-tutorial cluster-info
kubectl --context kind-operator-tutorial get nodes
```

## Automated Setup & Verification

```bash
./steps/01-cluster-setup/apply.sh
./steps/01-cluster-setup/test.sh
```

### Expected Output

```text
=== Step 01: Verifying Kind Cluster ===
[PASS] kubeconfig context kind-operator-tutorial exists
[PASS] kubectl cluster-info succeeded
[INFO] Waiting (up to 120s) for: all cluster nodes are Ready
[PASS] all cluster nodes are Ready

Summary: 3 passed, 0 failed
```
