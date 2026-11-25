# Step 00: Prerequisites

Before creating your operator, check that the required tools are installed and working.

## Required Tools

| Tool | Minimum Version | What It Does |
| --- | --- | --- |
| **Go** | `>= 1.22` | Compiles your operator and runs tests |
| **Docker or Podman** | Any modern version | Runs containers for `kind` and builds the operator image |
| **kind** | Any modern version | Runs a local Kubernetes cluster inside containers |
| **kubectl** | Matches cluster version | Talks to the Kubernetes cluster |
| **kubebuilder** | v4.x | Generates the Go project, API files, and Kubernetes YAML |
| **make** | GNU Make | Runs shortcuts for code generation, building, testing, and deploying |

## Install Commands (Linux / macOS)

### 1. Go (`>= 1.22`)
Install Go from <https://go.dev/doc/install> or your package manager, then check:
```bash
go version
```

### 2. Docker or Podman
Install **Docker** or **Podman** (the scripts pick the right one automatically; override with `CONTAINER_TOOL=docker|podman`):

**Docker:**
```bash
docker info
```

**Podman:**
Install Podman with your package manager (for example `dnf install podman` or `apt install podman`), then check:
```bash
podman info
stat -fc %T /sys/fs/cgroup   # should print 'cgroup2fs' for rootless kind
```

### 3. kind
```bash
go install sigs.k8s.io/kind@latest
```
Make sure `$(go env GOPATH)/bin` is in your `PATH`.

### 4. kubectl
Follow <https://kubernetes.io/docs/tasks/tools/> or use your package manager:
```bash
kubectl version --client
```

### 5. kubebuilder
```bash
curl -L -o kubebuilder "https://go.kubebuilder.io/dl/latest/$(go env GOOS)/$(go env GOARCH)"
chmod +x kubebuilder
sudo mv kubebuilder /usr/local/bin/
```

### 6. make
Usually already installed on Linux/macOS (`build-essential` on Debian/Ubuntu, Xcode Command Line Tools on macOS).

## Verification

Run the check script for this step:

```bash
./steps/00-prerequisites/test.sh
```

### Expected Output

```text
=== Step 00: Checking Prerequisites ===
[INFO] Container tool: docker (override with CONTAINER_TOOL=docker|podman)
[PASS] Command available: go (/usr/bin/go)
[PASS] Command available: docker (/usr/bin/docker)
[PASS] Command available: kind (/home/user/go/bin/kind)
[PASS] Command available: kubectl (/usr/local/bin/kubectl)
[PASS] Command available: kubebuilder (/usr/local/bin/kubebuilder)
[PASS] Command available: make (/usr/bin/make)
[PASS] Go version >= 1.22 (found go1.23.x)
[PASS] docker is working

Summary: 8 passed, 0 failed
```
