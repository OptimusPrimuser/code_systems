# OIDC, SAML & OAuth2 Auth Broker Tutorial (Go CLI -> Kubernetes Operator)

A hands-on, 27-step guide (`00`–`26`) to building a unified **Identity Client Broker** that performs **Create, Read, Update, and Delete (CRUD)** operations for **OAuth 2.0**, **OpenID Connect (OIDC)**, and **SAML 2.0** clients across pluggable Identity Providers (IdPs)—tested locally against **Keycloak**, built first as a **Go library & CLI**, and then translated into a **Kubernetes Operator** using **Kubebuilder (v4)**.

> **Prerequisite:** This tutorial assumes you have already completed the [Kubernetes Operator Tutorial](../operator_tutorial/README.md) (or are comfortable with Kubebuilder CRDs, `CreateOrUpdate`, `OwnerReferences`, `envtest`, and `kind`). Here we skip basic Kubebuilder intro and focus on IAM protocols, pluggable provider drivers, finalizers, cross-resource watches, and external drift healing.

New to OAuth 2.0, OIDC, or SAML 2.0? Read the [Protocols Primer](PROTOCOLS_PRIMER.md) first—no Kubernetes background required.

## What You Build

Instead of writing separate integration scripts for every Identity Provider, you build one unified **control-plane broker** with a clean Go `Provider` interface and two real drivers:

1. **Generic RFC 7591 / 7592 Dynamic Client Registration (`dcr`) driver** — works with *any* standards-compliant OAuth 2.0 / OIDC provider via `/.well-known/openid-configuration`.
2. **Keycloak Admin REST + SAML 2.0 (`keycloak`) driver** — manages OAuth 2.0, OIDC, and SAML 2.0 clients (including SAML SP/IdP Metadata XML and X.509 certificates), plus an **`inmemory` driver** and a shared **Conformance Test Suite** for fast offline tests.

In **Phases 0–2 (Steps 00–14)** you build the pure-Go library and `authbroker` CLI against a local Keycloak container. In **Phase 3 (Steps 15–26)** you wrap that exact Go library into **`auth-broker-operator`** (`identity.example.com/v1alpha1`) managing two CRDs:

- **`IdentityProvider`**: points to Keycloak (or any DCR IdP) + an admin credentials `Secret`.
- **`AuthClient`**: declares an OAuth2, OIDC, or SAML client, syncs it into the upstream IdP, writes the resulting credentials/metadata into an owned `Secret`, repairs manual drift in Keycloak, and deletes the upstream client via a **finalizer** when the CR is deleted.

## Architecture Overview

```mermaid
graph LR
  CLI[authbroker CLI] --> Svc[pkg/broker Service]
  Rec[AuthClientReconciler] --> Svc
  Svc --> Iface[Provider Interface]
  Iface --> DCR[dcr Driver - OAuth2 and OIDC]
  Iface --> KC[keycloak Driver - OAuth2 OIDC SAML]
  Iface --> Mem[inmemory Driver - Unit Tests]
  DCR -->|RFC 7591 and 7592| IdP[Keycloak or Any IdP]
  KC -->|Admin REST and SAML XML| IdP
  Rec -->|Creates and Updates| Sec[Output Credentials Secret]
```

If your viewer does not render Mermaid, here is the same flow:

```text
  authbroker CLI (Phase 2) ----+
                               |--> pkg/broker Service --> Provider Interface
  AuthClientReconciler (Ph 3) -+                                |
       |                                    +-------------------+-------------------+
       v                                    v                   v                   v
  Output Credentials Secret           dcr Driver          keycloak Driver     inmemory Driver
                                     (OAuth2/OIDC)      (OAuth2/OIDC/SAML)     (Unit Tests)
                                            |                   |
                                            +---------+---------+
                                                      v
                                            Keycloak / Any IdP
```

## Fixed Names & Defaults

| Setting | Default Value | Env Var / Flag |
| --- | --- | --- |
| Project Name | `auth-broker` (chosen in Step 03) | `PROJECT_NAME` / `--name` |
| Project Directory | `auth_broker_tutorial/<project-name>` (chosen in Step 03) | `PROJECT_DIR` / `--dir` |
| Go Module | `example.com/<project-name>` | `REPO` / `--repo` |
| Local Keycloak Container | `auth-broker-keycloak` (`quay.io/keycloak/keycloak:26.0`) | `KEYCLOAK_CONTAINER` / `KEYCLOAK_IMAGE` |
| Local Keycloak URL / Realm | `http://127.0.0.1:8080` / `broker-demo` | `KEYCLOAK_URL` / `KEYCLOAK_REALM` |
| API Group / Version / Kinds | `identity.example.com` / `v1alpha1` / `IdentityProvider`, `AuthClient` | — |
| kind Cluster | `auth-broker-tutorial` | `CLUSTER_NAME` / `--cluster` |
| Container Tool | auto-detected (`docker`, else `podman`) | `CONTAINER_TOOL` / `--container-tool` |
| Operator Image | `<project-name>:v0.1.0` (Docker) / `localhost/<project-name>:v0.1.0` (Podman) | `IMG` / `--img` |
| Operator Namespace | `<project-name>-system` | `OPERATOR_NS` |
| IdP / Demo Namespaces | `idp-system` / `broker-demo` | `IDP_NS` / `DEMO_NS` |

> **Note:** Examples in this guide use the default name `auth-broker`. If you pick a custom name in Step 03, all later scripts read it from `.tutorial.env` automatically.

## Prerequisites

You need Linux or macOS (or WSL2 on Windows) with:
- Completion of [Kubernetes Operator Tutorial](../operator_tutorial/README.md) (recommended prerequisite)
- **Go** `>= 1.22`
- **Docker** **or** **Podman** (picked automatically; force one with `CONTAINER_TOOL=podman`)
- **kind**, **kubectl**, **kubebuilder** (v4), **make**
- **curl**, **jq**, **openssl**

See [Step 00: Prerequisites](steps/00-prerequisites/README.md) for install commands and checks.

## Tutorial Steps

### Phase 0: Foundations & Raw Protocols

| Step | Topic | Automated Setup | Verification |
| --- | --- | --- | --- |
| 00 | [Prerequisites & Operator Refresher](steps/00-prerequisites/README.md) | — | [`test.sh`](steps/00-prerequisites/test.sh) |
| 01 | [Start Local Keycloak Container](steps/01-local-keycloak/README.md) | [`apply.sh`](steps/01-local-keycloak/apply.sh) | [`test.sh`](steps/01-local-keycloak/test.sh) |
| 02 | [Explore OIDC, OAuth2 & SAML with `curl`](steps/02-explore-protocols-curl/README.md) | — | [`test.sh`](steps/02-explore-protocols-curl/test.sh) |

### Phase 1: Pure Go Broker Library

| Step | Topic | Automated Setup | Verification |
| --- | --- | --- | --- |
| 03 | [Scaffold Go Project](steps/03-scaffold-go-project/README.md) | [`apply.sh`](steps/03-scaffold-go-project/apply.sh) | [`test.sh`](steps/03-scaffold-go-project/test.sh) |
| 04 | [Unified Domain Model & Validation](steps/04-domain-model-validation/README.md) | — (you write the code) | [`test.sh`](steps/04-domain-model-validation/test.sh) |
| 05 | [`Provider` Interface, Registry & In-Memory Driver](steps/05-provider-interface-inmemory/README.md) | — (you write the code) | [`test.sh`](steps/05-provider-interface-inmemory/test.sh) |
| 06 | [Shared Provider Conformance Test Suite](steps/06-conformance-test-suite/README.md) | — (you write the code) | [`test.sh`](steps/06-conformance-test-suite/test.sh) |
| 07 | [OIDC Discovery & RFC 7591 Client Creation](steps/07-dcr-discovery-create/README.md) | — (you write the code) | [`test.sh`](steps/07-dcr-discovery-create/test.sh) |
| 08 | [RFC 7592 Dynamic Client Management (CRUD)](steps/08-dcr-manage-crud/README.md) | — (you write the code) | [`test.sh`](steps/08-dcr-manage-crud/test.sh) |
| 09 | [Keycloak Admin REST Driver (OAuth2 & OIDC)](steps/09-keycloak-admin-oauth-oidc/README.md) | — (you write the code) | [`test.sh`](steps/09-keycloak-admin-oauth-oidc/test.sh) |
| 10 | [SAML 2.0 Metadata XML Helpers](steps/10-saml-metadata-xml/README.md) | — (you write the code) | [`test.sh`](steps/10-saml-metadata-xml/test.sh) |
| 11 | [Add SAML 2.0 CRUD to Keycloak Driver](steps/11-keycloak-saml-crud/README.md) | — (you write the code) | [`test.sh`](steps/11-keycloak-saml-crud/test.sh) |

### Phase 2: Standalone Go CLI Tool

| Step | Topic | Automated Setup | Verification |
| --- | --- | --- | --- |
| 12 | [Broker Service & Local State Store](steps/12-broker-service-state/README.md) | — (you write the code) | [`test.sh`](steps/12-broker-service-state/test.sh) |
| 13 | [Build the `authbroker` CLI](steps/13-build-cli/README.md) | — (you write the code) | [`test.sh`](steps/13-build-cli/test.sh) |
| 14 | [Phase 1 End-to-End Verification](steps/14-phase1-e2e-verification/README.md) | — | [`test.sh`](steps/14-phase1-e2e-verification/test.sh) |

### Phase 3: Kubernetes Operator

| Step | Topic | Automated Setup | Verification |
| --- | --- | --- | --- |
| 15 | [`kind` Cluster & In-Cluster Keycloak](steps/15-kind-and-incluster-keycloak/README.md) | [`apply.sh`](steps/15-kind-and-incluster-keycloak/apply.sh) | [`test.sh`](steps/15-kind-and-incluster-keycloak/test.sh) |
| 16 | [Promote Project to Kubebuilder v4 Operator](steps/16-promote-to-operator/README.md) | [`apply.sh`](steps/16-promote-to-operator/apply.sh) | [`test.sh`](steps/16-promote-to-operator/test.sh) |
| 17 | [Define `IdentityProvider` CRD Types & Validation](steps/17-define-idp-crd/README.md) | — (you write the code) | [`test.sh`](steps/17-define-idp-crd/test.sh) |
| 18 | [Define `AuthClient` CRD Types & Validation](steps/18-define-authclient-crd/README.md) | — (you write the code) | [`test.sh`](steps/18-define-authclient-crd/test.sh) |
| 19 | [Install & Validate CRDs](steps/19-install-validate-crds/README.md) | [`apply.sh`](steps/19-install-validate-crds/apply.sh) | [`test.sh`](steps/19-install-validate-crds/test.sh) |
| 20 | [Implement `IdentityProviderReconciler`](steps/20-implement-idp-reconciler/README.md) | — (you write the code) | [`test.sh`](steps/20-implement-idp-reconciler/test.sh) |
| 21 | [Implement `AuthClientReconciler` (CRUD & Secrets)](steps/21-implement-authclient-reconciler/README.md) | — (you write the code) | [`test.sh`](steps/21-implement-authclient-reconciler/test.sh) |
| 22 | [Finalizers, Cross-Resource Watches & Drift Resync](steps/22-finalizers-watches-drift/README.md) | — (you write the code) | [`test.sh`](steps/22-finalizers-watches-drift/test.sh) |
| 23 | [Unit & Integration Tests with `envtest`](steps/23-envtest-unit-tests/README.md) | — (you write the code) | [`test.sh`](steps/23-envtest-unit-tests/test.sh) |
| 24 | [Run Locally & Test Drift Healing + Finalizers](steps/24-run-locally-drift-finalizer/README.md) | — | [`test.sh`](steps/24-run-locally-drift-finalizer/test.sh) |
| 25 | [Build & Deploy Operator In-Cluster](steps/25-deploy-in-cluster/README.md) | [`apply.sh`](steps/25-deploy-in-cluster/apply.sh) | [`test.sh`](steps/25-deploy-in-cluster/test.sh) |
| 26 | [Cleanup & Adding a New Provider](steps/26-cleanup-and-extending/README.md) | [`cleanup.sh`](steps/26-cleanup-and-extending/cleanup.sh) | [`test.sh`](steps/26-cleanup-and-extending/test.sh) |

## Running the Tutorial

### Option A: Step-by-Step (Recommended)

Setup steps (**01, 03, 15, 16, 19, 25**) include `apply.sh` scripts. Coding steps (**04–13, 17–18, 20–23**) give you checklists and guides—write the Go code yourself, then run `./steps/NN-*/test.sh`.

### Option B: Run with `run-all.sh`

From inside `auth_broker_tutorial/`:

```bash
./run-all.sh
```

`run-all.sh` stops at each coding step until your implementation passes `test.sh`. Pick up again with `--from NN` or check one step with `--only NN`:

```bash
./run-all.sh --from 04
./run-all.sh --only 14
```

### Script Options

Every `apply.sh`, `test.sh`, `cleanup.sh`, and `run-all.sh` script accepts the same common flags:

| Flag | Description |
| --- | --- |
| `--dir PATH` | Target project folder |
| `--name NAME` | Project name (lowercase letters, digits, and `-`) |
| `--repo MODULE` | Go module path |
| `--cluster NAME` | `kind` cluster name |
| `--img IMAGE` | Operator container image |
| `--container-tool TOOL` | Container runtime (`docker` or `podman`) |
| `-h`, `--help` | Show help and defaults |

**Precedence:** `CLI flag > environment variable > .tutorial.env > default`

### Using Podman

The scripts auto-detect `podman` if Docker is not installed (or force it with `CONTAINER_TOOL=podman`). They export `KIND_EXPERIMENTAL_PROVIDER=podman` and default `IMG` to `localhost/auth-broker:v0.1.0`.

## Reference Solutions (Optional Spoilers)

Try solving the coding steps from the checklists first. Full working reference code and test fixtures live under `solution/`:
- Phase 1 Go library & CLI: `solution/phase1/`
- Phase 3 Operator code: `solution/phase3/`
- Keycloak configs: `solution/keycloak/`
- Test fixtures (JSON specs & Kubernetes CRs): `solution/fixtures/`

## Troubleshooting

- **Keycloak takes 20–45s to boot**: Step 01 and Step 15 wait automatically on `/.well-known/openid-configuration`. Check `docker logs auth-broker-keycloak` (or `podman logs auth-broker-keycloak`) if it times out.
- **Port `8080` already in use**: Override `KEYCLOAK_URL=http://127.0.0.1:8085` (and re-run Step 01 after mapping port `8085` or stopping the conflicting process).
- **Rootless Podman `kind create cluster` fails**: Run `kind` inside a delegated cgroup v2 scope (`systemd-run --user --scope --property=Delegate=yes ...`)—see [Step 15](steps/15-kind-and-incluster-keycloak/README.md).
- **Podman `make docker-build` fails (`buildah#6417`)**: If `.dockerignore` starts with `**`, add `!cmd`, `!api`, `!internal`, `!pkg` (or `!*/`) above `!**/*.go`—see [Step 25](steps/25-deploy-in-cluster/README.md).
- **DCR `Update` / `Delete` returns `401 Unauthorized`**: RFC 7592 requires the per-client **Registration Access Token** returned during `POST` creation (and Keycloak may rotate it on `PUT`). Make sure your DCR driver saves and updates that token!
- **Step 25 warns about a running `bin/manager` process**: Stop any local `bin/manager` from Step 24 before deploying in-cluster.
