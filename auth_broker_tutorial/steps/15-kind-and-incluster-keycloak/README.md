# Step 15: `kind` Cluster & In-Cluster Keycloak

Now we enter **Phase 3: Kubernetes Operator**. First, create a local `kind` Kubernetes cluster and deploy Keycloak inside an `idp-system` namespace so both your local operator (Step 24) and in-cluster operator (Step 25) have an upstream IdP inside Kubernetes.

## Key Ideas

1. **In-Cluster Service DNS**: Inside the cluster, pods reach Keycloak at `http://keycloak.idp-system.svc.cluster.local:8080`. When running the operator locally on your laptop in Step 24, `kubectl port-forward` bridges `127.0.0.1:18080` to that same `Service`.
2. **Podman + `kind` Note**: If you are using rootless Podman and `kind create cluster` fails with a cgroup error, run it inside a delegated cgroup v2 scope:
   ```bash
   systemd-run --user --scope --property=Delegate=yes ./steps/15-kind-and-incluster-keycloak/apply.sh
   ```

## Automated Setup & Verification

```bash
./steps/15-kind-and-incluster-keycloak/apply.sh
./steps/15-kind-and-incluster-keycloak/test.sh
```
