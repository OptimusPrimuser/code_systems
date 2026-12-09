# Step 10: Build & Deploy Inside the Cluster

Now package your operator into a container image, load it into `kind`, and deploy it inside the cluster so it runs on its own like a real production operator.

## Key Ideas

Deploying your operator inside the cluster works in three stages:

1. **Build (`make docker-build`)**: Uses the scaffolded `Dockerfile` to package `manager` into a container image.
2. **Load (`kind load`)**: Copies that local image straight into the `kind` node so Kubernetes can run it without pushing to a remote registry.
3. **Deploy (`make deploy`)**: First updates the controller-manager image in `config/manager/kustomization.yaml` via `kustomize edit set image controller=${IMG}`, then uses Kustomize (`config/default`) to install:
   - Namespace `app-operator-system` (`<project-name>-system` if you chose a custom project name)
   - ServiceAccount, ClusterRole (`config/rbac/role.yaml`), and ClusterRoleBinding
   - Deployment `app-operator-controller-manager` (`<project-name>-controller-manager` if you chose a custom project name)

```mermaid
graph LR
  Code[Your Code] -->|make docker-build| Img[Local Image Docker or Podman]
  Img -->|kind load| Node[Image inside kind node]
  Node -->|make deploy| Pod[Pod controller-manager in system namespace]
  RBAC[ServiceAccount and ClusterRole] -->|grants access to| Pod
  Pod -->|watches in-cluster| CRs[App CRs]
```

> **Don't run two operators at once:** Make sure any local `make run` or `bin/manager` process from Steps 08–09 is stopped before testing the in-cluster Pod.

## Manual Commands

```bash
kubectl config use-context kind-operator-tutorial
cd app-operator

make docker-build IMG=app-operator:v0.1.0
kind load docker-image app-operator:v0.1.0 --name operator-tutorial
make deploy IMG=app-operator:v0.1.0

kubectl --context kind-operator-tutorial get pods -n app-operator-system
kubectl --context kind-operator-tutorial logs -n app-operator-system deployment/app-operator-controller-manager -f
```

### Using Podman

With Podman, pass `CONTAINER_TOOL=podman` to `make docker-build` (`docker-build` is just the Makefile target name; `CONTAINER_TOOL` chooses the binary), export `KIND_EXPERIMENTAL_PROVIDER=podman`, save and load a `.tar` archive (`kind load docker-image` is unreliable with Podman), and include the `localhost/` prefix:

```bash
export KIND_EXPERIMENTAL_PROVIDER=podman
make docker-build CONTAINER_TOOL=podman IMG=localhost/app-operator:v0.1.0
podman save -o /tmp/app-operator.tar localhost/app-operator:v0.1.0
kind load image-archive /tmp/app-operator.tar --name operator-tutorial
make deploy IMG=localhost/app-operator:v0.1.0
```

> **Why `localhost/`?** Podman tags local images as `localhost/...`. If you deploy with `IMG=app-operator:v0.1.0`, Kubernetes tries to pull from `docker.io/library/app-operator:v0.1.0` and the Pod gets stuck in `ErrImagePull`.

> **Podman `.dockerignore` gotcha (`buildah#6417`):** If `make docker-build` fails with `package cmd/main.go is not in std`, it's because Kubebuilder's `.dockerignore` starts with `**` followed by `!**/*.go`. Docker peeks inside ignored folders to find `.go` files, while Podman (Buildah) stops walking as soon as a folder matches `**`—so `go.mod`/`go.sum` at the root get copied, but `cmd/main.go`, `api/`, and `internal/` are skipped. Fix it by un-ignoring your source directories above `!**/*.go` in `<project-dir>/.dockerignore`:
> ```gitignore
> !cmd
> !api
> !api/v1alpha1
> !internal
> !internal/controller
> ```
> (Or use `!*/` to let Buildah traverse all directories.)

## Automated Setup & Verification

```bash
./steps/10-deploy-in-cluster/apply.sh
./steps/10-deploy-in-cluster/test.sh
```

### Expected Output

```text
=== Step 10: Verifying In-Cluster Operator Deployment ===
[PASS] No conflicting local bin/manager process is running
[PASS] Deployment app-operator-controller-manager rolled out
[PASS] Controller manager pod is Running
[PASS] Applied App/app-sample in app-demo
...
[PASS] Service app-sample is garbage collected

Summary: 15 passed, 0 failed
```
