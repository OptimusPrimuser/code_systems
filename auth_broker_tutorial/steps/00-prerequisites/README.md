# Step 00: Prerequisites & Operator Refresher

Before building the auth broker, verify that your local toolchain is ready and review the two foundations this tutorial builds on:

1. **Kubernetes Operator fundamentals** — Complete the [Kubernetes Operator Tutorial](../../../operator_tutorial/README.md) first if you haven't already. Phase 3 assumes you already know how `spec` vs `status`, Kubebuilder markers, `CreateOrUpdate`, `OwnerReferences`, and `envtest` work.
2. **Identity protocols** — Read the [Protocols Primer](../../PROTOCOLS_PRIMER.md) to see how OAuth 2.0, OIDC, Dynamic Client Registration (RFC 7591/7592), and SAML 2.0 fit together.

## Required Tools

| Tool | Minimum Version | What It Does |
| --- | --- | --- |
| **Go** | `>= 1.22` | Compiles both the Phase 1 CLI/library and the Phase 3 operator |
| **Docker or Podman** | Any modern version | Runs local Keycloak and `kind` Kubernetes nodes |
| **kind** | Any modern version | Runs a local Kubernetes cluster inside containers |
| **kubectl** | Matches cluster version | Talks to the Kubernetes cluster |
| **kubebuilder** | v4.x | Scaffolds the Phase 3 Kubernetes operator |
| **make** | GNU Make | Runs code generation, builds, and deploys |
| **curl** & **jq** | Any modern version | Explores Keycloak HTTP APIs and checks JSON outputs |
| **openssl** | Any modern version | Inspects generated X.509 certificates |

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
...
[PASS] Go version >= 1.22 (found go1.23.x)
[PASS] docker is working

Summary: 11 passed, 0 failed
```
