# Step 25: Build & Deploy Operator In-Cluster

Package your operator as a container image, load it into `kind`, deploy it via `make deploy` in namespace `<project-name>-system`, and run the full end-to-end verification using in-cluster DNS (`http://keycloak.idp-system.svc.cluster.local:8080`).

## Using Podman

- **Image name**: `localhost/<project-name>:v0.1.0` (handled automatically by scripts so Kubernetes does not try to pull from `docker.io`).
- **`.dockerignore` gotcha (`buildah#6417`)**: Kubebuilder's `.dockerignore` starts with `**`. With Podman/Buildah, add `!cmd`, `!api`, `!internal`, `!pkg` (or `!*/`) above `!**/*.go` if `make docker-build` complains that packages are missing.

## Automated Setup & Verification

Make sure you stopped any local `bin/manager` process before running:

```bash
./steps/25-deploy-in-cluster/apply.sh
./steps/25-deploy-in-cluster/test.sh
```
