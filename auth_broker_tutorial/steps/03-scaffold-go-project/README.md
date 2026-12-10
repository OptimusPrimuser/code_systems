# Step 03: Scaffold the Go Project (`auth-broker`)

In this step, you initialize a clean Go module and directory layout that will start as a pure Go library + CLI (Phases 1–2) and later evolve into a Kubebuilder operator (Phase 3) inside the same module.

## Project Layout

```text
<project-dir>/
├── go.mod
├── .auth-broker-project      # Marker file for tutorial scripts
├── cmd/authbroker/           # CLI binary (Phase 2)
└── pkg/
    ├── broker/               # Unified ClientSpec, ClientRecord, Service, StateStore
    ├── provider/             # Pluggable Provider interface & Registry
    │   ├── inmemory/         # Thread-safe in-memory driver
    │   ├── dcr/              # Generic RFC 7591/7592 driver
    │   └── keycloak/         # Keycloak Admin REST + SAML 2.0 driver
    ├── providertest/         # Shared Provider Conformance Test Suite
    └── samlmeta/             # Pure-Go SAML 2.0 XML & cert helpers
```

## Automated Setup & Verification

Run `apply.sh` (it prompts interactively when run in a terminal, or accepts `--name`, `--dir`, `--repo`):

```bash
./steps/03-scaffold-go-project/apply.sh
./steps/03-scaffold-go-project/test.sh
```
