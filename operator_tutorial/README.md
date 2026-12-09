# Kubernetes Operator Tutorial (Go + Kubebuilder)

A hands-on guide to building and testing a Kubernetes Operator in **Go** using **Kubebuilder (v4)**.

In this tutorial, you build **`app-operator`**. You give Kubernetes a new resource type called **`App`** (`apps.webapp.example.com`, version `v1alpha1`), and your operator automatically:

- Creates and updates a **`Deployment`** with the container image, replica count, and port you asked for
- Creates and updates a **`Service`** so the app can receive traffic
- Reports status (`.status.availableReplicas` and an `Available` condition) and supports `kubectl scale`
- Fixes manual changes (self-healing) and lets Kubernetes clean up owned resources when you delete an `App`

## How the Reconcile Loop Works

```mermaid
graph LR
  CR[App CR] -->|watched via For| Q[Workqueue]
  Dep[Owned Deployment] -->|watched via Owns| Q
  Svc[Owned Service] -->|watched via Owns| Q
  Q -->|triggers| Rec[AppReconciler Reconcile]
  Rec -->|1 fetch App| API[Kubernetes API Server]
  Rec -->|2 CreateOrUpdate plus OwnerRef| Dep
  Rec -->|3 CreateOrUpdate plus OwnerRef| Svc
  Rec -->|4 update status| CR
```

If your viewer does not render Mermaid, here is the same flow:

```text
  App CR ------------(For)----------+
  Deployment (owned) --(Owns)-------+--> Workqueue --> AppReconciler.Reconcile()
  Service (owned) -----(Owns)-------+                         |
                                                              |
     1. Get App from the API server  <------------------------+
     2. CreateOrUpdate Deployment + SetControllerReference
     3. CreateOrUpdate Service    + SetControllerReference
     4. Status().Update(App)  (availableReplicas, Available condition)
```

## Fixed Names & Defaults

| Setting | Default Value | Env Var / Flag |
| --- | --- | --- |
| Project Name | `app-operator` (chosen in Step 02) | `PROJECT_NAME` / `--name` |
| Project Directory | `operator_tutorial/<project-name>` (chosen in Step 02) | `PROJECT_DIR` / `--dir` |
| Go Module | `example.com/<project-name>` | `REPO` / `--repo` |
| API Group / Version / Kind | `webapp` / `v1alpha1` / `App` | — |
| CRD Name | `apps.webapp.example.com` | — |
| kind Cluster | `operator-tutorial` | `CLUSTER_NAME` / `--cluster` |
| Container Tool | auto-detected (`docker`, else `podman`) | `CONTAINER_TOOL` / `--container-tool` |
| Operator Image | `<project-name>:v0.1.0` (Docker) / `localhost/<project-name>:v0.1.0` (Podman) | `IMG` / `--img` |
| Operator Namespace | `<project-name>-system` | `OPERATOR_NS` |
| Manager Deployment | `<project-name>-controller-manager` | `MANAGER_DEPLOY` |
| Demo Namespace | `app-demo` | `DEMO_NS` |

> **Note:** Examples in this guide use the default name `app-operator`. If you pick your own name in Step 02, all later scripts read it from `.tutorial.env` automatically—just swap in your name when typing commands by hand.

## Prerequisites

You need Linux or macOS (or WSL2 on Windows) with:
- **Go** `>= 1.22`
- **Docker** **or** **Podman** (picked automatically; force one with `CONTAINER_TOOL=podman`)
- **kind**
- **kubectl**
- **kubebuilder** (v4)
- **make**

See [Step 00: Prerequisites](steps/00-prerequisites/README.md) for install commands and checks.

## Tutorial Steps

Each step folder has a `README.md` (what to do and why), a setup script (`apply.sh` or `cleanup.sh`) for cluster/scaffolding steps, and a `test.sh` script to check your work.

| Step | Topic | Automated Setup | Verification |
| --- | --- | --- | --- |
| 00 | [Prerequisites](steps/00-prerequisites/README.md) | — | [`test.sh`](steps/00-prerequisites/test.sh) |
| 01 | [Kind Cluster Setup](steps/01-cluster-setup/README.md) | [`apply.sh`](steps/01-cluster-setup/apply.sh) | [`test.sh`](steps/01-cluster-setup/test.sh) |
| 02 | [Scaffold Kubebuilder Project](steps/02-scaffold-project/README.md) | [`apply.sh`](steps/02-scaffold-project/apply.sh) | [`test.sh`](steps/02-scaffold-project/test.sh) |
| 03 | [Create API & Controller Stub](steps/03-create-api/README.md) | [`apply.sh`](steps/03-create-api/apply.sh) | [`test.sh`](steps/03-create-api/test.sh) |
| 04 | [Define CRD Types & Validation](steps/04-define-crd-types/README.md) | — (you write the code) | [`test.sh`](steps/04-define-crd-types/test.sh) |
| 05 | [Install & Test CRD Schema](steps/05-install-crd/README.md) | [`apply.sh`](steps/05-install-crd/apply.sh) | [`test.sh`](steps/05-install-crd/test.sh) |
| 06 | [Implement Reconciler & RBAC](steps/06-implement-reconciler/README.md) | — (you write the code) | [`test.sh`](steps/06-implement-reconciler/test.sh) |
| 07 | [Unit & Integration Tests with envtest](steps/07-unit-tests-envtest/README.md) | — (you write the code) | [`test.sh`](steps/07-unit-tests-envtest/test.sh) |
| 08 | [Run Locally Against kind](steps/08-run-locally/README.md) | — | [`test.sh`](steps/08-run-locally/test.sh) |
| 09 | [Self-Healing & Drift Detection](steps/09-self-healing/README.md) | — | [`test.sh`](steps/09-self-healing/test.sh) |
| 10 | [Build & Deploy Inside Cluster](steps/10-deploy-in-cluster/README.md) | [`apply.sh`](steps/10-deploy-in-cluster/apply.sh) | [`test.sh`](steps/10-deploy-in-cluster/test.sh) |
| 11 | [Cleanup & Next Steps](steps/11-cleanup/README.md) | [`cleanup.sh`](steps/11-cleanup/cleanup.sh) | [`test.sh`](steps/11-cleanup/test.sh) |

## Running the Tutorial

### Option A: Go Step-by-Step (Recommended)

Steps **01, 02, 03, 05, and 10** come with `apply.sh` scripts to handle setup work for you. Steps **04, 06, and 07** are coding steps: read the goals and hints in each `steps/NN-*/README.md`, write the Go code yourself, and run `./steps/NN-*/test.sh` to verify it.

### Option B: Run with `run-all.sh`

From inside `operator_tutorial/`:

```bash
./run-all.sh
```

`run-all.sh` runs each step's setup script (if it has one) followed by `test.sh`. It stops on coding steps (**04, 06, 07**) until you write the code. Once you finish a coding step, pick up from there with `--from NN` or check a single step with `--only NN`:

When run in a terminal, Step 02 asks for your project name, folder, and Go module path. To skip the prompts and pass them upfront:

```bash
PROJECT_NAME=my-operator PROJECT_DIR=/tmp/my-operator ./run-all.sh
```

Resume from a specific step or run one step:

```bash
./run-all.sh --from 04
./run-all.sh --only 07
```

### Script Options

Every `apply.sh`, `test.sh`, `cleanup.sh`, and `run-all.sh` script takes the same common flags (run any script with `--help` to see them):

| Flag | Description |
| --- | --- |
| `--dir PATH` | Target project folder |
| `--name NAME` | Project name (lowercase letters, digits, and `-`) |
| `--repo MODULE` | Go module path |
| `--cluster NAME` | kind cluster name |
| `--img IMAGE` | Operator container image |
| `--container-tool TOOL` | Container runtime (`docker` or `podman`) |
| `-h`, `--help` | Show help and defaults |

**Which wins when more than one is set:** `CLI flag > environment variable > .tutorial.env > default`

Examples:

```bash
./steps/05-install-crd/test.sh --cluster my-cluster
./steps/02-scaffold-project/test.sh --dir ~/work/my-operator --name my-operator
./run-all.sh --from 03 --name my-operator --dir ~/work/my-operator --container-tool podman
```

### Using Podman

The scripts detect `docker` or `podman` automatically (use `CONTAINER_TOOL=podman` if both are installed):

```bash
CONTAINER_TOOL=podman ./run-all.sh
```

The scripts automatically set `KIND_EXPERIMENTAL_PROVIDER=podman` and default `IMG` to `localhost/app-operator:v0.1.0`. If you run `kind` by hand in your shell, export the provider first:

```bash
export KIND_EXPERIMENTAL_PROVIDER=podman
```

## Reference Solutions (Optional Spoilers)

Try solving the coding steps using the checklists and hints first. If you get stuck, full working code is under [`solution/`](solution/) (the `.yaml` files are also used as test fixtures by `test.sh`):
- [`solution/app_types.go`](solution/app_types.go)
- [`solution/app_controller.go`](solution/app_controller.go)
- [`solution/app_controller_test.go`](solution/app_controller_test.go)
- [`solution/webapp_v1alpha1_app.yaml`](solution/webapp_v1alpha1_app.yaml)
- [`solution/invalid_app.yaml`](solution/invalid_app.yaml)

## Troubleshooting

- **`docker info` fails / permission denied**: Make sure Docker is running and your user is in the `docker` group (`sudo usermod -aG docker "$USER"`). If you have the `docker` CLI installed with no daemon running and want to use Podman instead, pass `CONTAINER_TOOL=podman`.
- **Rootless Podman `kind create cluster` fails (cgroup delegation)**: Rootless Podman needs cgroup v2 with controller delegation turned on. If creating the cluster fails, run it in a delegated user scope:
  ```bash
  systemd-run --user --scope --property=Delegate=yes kind create cluster --name operator-tutorial
  ```
- **`make test` fails downloading envtest binaries**: On the first run, `make test` downloads `setup-envtest` and Kubernetes binaries (`kube-apiserver`, `etcd`), which requires internet access.
- **`make docker-build` with Podman fails with `package cmd/main.go is not in std`**: Podman (Buildah `buildah#6417`) stops traversing directories matched by `**` in Kubebuilder's `.dockerignore`, skipping `cmd/`, `api/`, and `internal/`. Add `!cmd`, `!api`, `!api/v1alpha1`, `!internal`, `!internal/controller` (or `!*/`) above `!**/*.go` in `.dockerignore`—see [Step 10](steps/10-deploy-in-cluster/README.md#using-podman).
- **Step 10 warns about a running `bin/manager` process**: If you left `make run` or `bin/manager` running from Steps 08–09, stop it before testing Step 10 so two operators don't fight over the same `App` resources.
- **`kind load` fails**: Make sure the cluster exists (`kind get clusters`, with `KIND_EXPERIMENTAL_PROVIDER=podman` exported for Podman) and the image tag matches `IMG` (`app-operator:v0.1.0` for Docker or `localhost/app-operator:v0.1.0` for Podman).
- **Pod stuck in `ErrImagePull` / `ImagePullBackOff` in Step 10**:
  - **Docker**: Run `kind load docker-image app-operator:v0.1.0 --name operator-tutorial` after `make docker-build`.
  - **Podman**: Load the image using `podman save` + `kind load image-archive` AND deploy with the `localhost/` prefix (`IMG=localhost/app-operator:v0.1.0`). Without `localhost/`, Kubernetes tries to pull from `docker.io/library/...` and fails.
