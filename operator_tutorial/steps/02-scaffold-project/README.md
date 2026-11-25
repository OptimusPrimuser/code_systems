# Step 02: Scaffold Kubebuilder Project

In this step, you pick your **project name**, **folder**, and **Go module path**, then generate the starting Go project with `kubebuilder init`.

## What Gets Created

`kubebuilder init` creates the project skeleton below—`Makefile` builds your Go manager and applies `config/` manifests, while `PROJECT` and `go.mod` track your module identity:

```mermaid
graph LR
  Meta[PROJECT and go.mod] -->|tracks| Info[Project name and Go module]
  Make[Makefile] -->|make build| Main[cmd/main.go Manager and :8081 healthz]
  Make -->|make install or deploy| Cfg[config Kustomize CRD RBAC Deploy]
  Cfg -->|applied to| K8S[Kubernetes Cluster]
```

- **`PROJECT`**: Small config file tracking your project name, domain, repo, and APIs.
- **`go.mod`**: Declares your Go module (default `example.com/<project-name>`) and adds `sigs.k8s.io/controller-runtime`.
- **`cmd/main.go`**: The `main()` entrypoint that starts the manager, serves health checks (`:8081/healthz`, `:8081/readyz`), and runs your controllers.
- **`config/`**: Kustomize YAML manifests for installing CRDs, RBAC permissions, and deploying the operator.
- **`Makefile`**: Shortcuts for `make build`, `make generate`, `make manifests`, `make test`, and `make deploy`.

### Naming Rules & Derived Names

- **Project name**: Must use only lowercase letters, numbers, and `-`, start and end with a letter or number, and be at most 63 characters (default: `app-operator`).
- **Names Kubebuilder builds from `--project-name <name>`**:
  - Operator namespace: `<name>-system`
  - Manager Deployment: `<name>-controller-manager`
  - Default container image: `<name>:v0.1.0` (Docker) or `localhost/<name>:v0.1.0` (Podman)
  - Default Go module: `example.com/<name>` (you can change this with `--repo`)
- **Saved settings (`.tutorial.env`)**: `apply.sh` saves your choices in `operator_tutorial/.tutorial.env` so Steps 03–11 automatically use the same project. To start fresh or change choices, delete `.tutorial.env` or run `./steps/02-scaffold-project/apply.sh` again.

## Manual Commands

```bash
mkdir -p <dir>
cd <dir>
kubebuilder init --domain example.com --repo <repo> --project-name <name>
make build
```

For example, with the defaults (`app-operator`):

```bash
mkdir -p app-operator
cd app-operator
kubebuilder init --domain example.com --repo example.com/app-operator --project-name app-operator
make build
```

## Automated Setup & Verification

### Interactive Mode

Run `apply.sh` in your terminal to be prompted for the project name, folder, and Go module (press `Enter` to keep the defaults):

```bash
./steps/02-scaffold-project/apply.sh
./steps/02-scaffold-project/test.sh
```

### Using Flags (No Prompts)

```bash
./steps/02-scaffold-project/apply.sh --dir ~/work/my-operator --name my-operator
# With a custom Go module path:
./steps/02-scaffold-project/apply.sh --dir ~/work/my-operator --name my-operator --repo github.com/me/my-operator
./steps/02-scaffold-project/test.sh
```

`test.sh` (like all other step scripts) also accepts `--dir`, `--name`, and `--repo` (for example, `./steps/02-scaffold-project/test.sh --dir ~/work/my-operator --name my-operator`), though you don't normally need them because `.tutorial.env` remembers your choice.

### Expected Output

```text
=== Step 02: Verifying Kubebuilder Project Scaffold ===
[INFO] Checking project '<name>' at <dir> (repo '<repo>')
[PASS] File exists: <dir>/PROJECT
[PASS] File <dir>/PROJECT contains 'projectName: <name>'
[PASS] File <dir>/go.mod contains 'module <repo>'
[PASS] File exists: <dir>/cmd/main.go
[PASS] File exists: <dir>/Makefile
[PASS] make build succeeded
[PASS] File exists: <dir>/bin/manager

Summary: 7 passed, 0 failed
```
