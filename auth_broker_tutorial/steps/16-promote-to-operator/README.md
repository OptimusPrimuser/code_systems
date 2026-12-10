# Step 16: Promote Project to a Kubebuilder v4 Operator

In this step, we evolve your existing Go module (`<project-dir>`) into a Kubebuilder v4 operator **without losing any of your Phase 1–2 code** (`pkg/` and `cmd/authbroker/`).

## Key Ideas

### 1. Single Evolving Go Module

Keeping the broker library (`pkg/broker`, `pkg/provider`, `pkg/samlmeta`) and the operator (`api/`, `internal/controller/`, `cmd/main.go`) in **one Go module** gives two big advantages:
- **Zero code duplication**: Your operator calls `pkg/provider/keycloak` and `pkg/provider/dcr` directly—the exact same drivers tested by `authbroker`.
- **Clean container builds**: `docker build` / `podman build` never has to reach outside the repository root for a `../` sibling module.

```text
<project-dir>/
├── cmd/
│   ├── authbroker/           # Preserved Phase 2 CLI
│   └── main.go               # Added Kubebuilder manager entrypoint
├── pkg/                      # Preserved Phase 1 broker library & drivers
├── api/v1alpha1/             # Added IdentityProvider & AuthClient CRD types
├── internal/controller/      # Added Reconcilers
├── config/                   # Added CRD/RBAC/Manager Kustomize YAML
├── Dockerfile                # Includes pkg/ alongside cmd/, api/, internal/
└── PROJECT
```

### 2. Two Custom Resource Definitions (`identity.example.com/v1alpha1`)

- **`IdentityProvider`**: Connection config + reference to an admin/IAT `Secret`.
- **`AuthClient`**: Desired OAuth2, OIDC, or SAML client referencing an `IdentityProvider`.

## Automated Setup & Verification

```bash
./steps/16-promote-to-operator/apply.sh
./steps/16-promote-to-operator/test.sh
```
