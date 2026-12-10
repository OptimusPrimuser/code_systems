# Step 12: Broker Service & Local State Store

In this step, **you** build the orchestration layer in `<project-dir>/pkg/broker/service.go` and a lightweight JSON token store in `<project-dir>/pkg/broker/store.go`.

## Key Ideas

### 1. Why the CLI Needs a Local State Store

Each time you run a CLI command (`authbroker client create`, then `authbroker client update`, then `authbroker client delete`), the OS starts a brand-new process. For `dcr`, that means the per-client `registration_access_token` from `create` would be forgotten by the time you run `update`!

`StateStore` saves each client's `RegistrationURI` and `RegistrationToken` in a local JSON file (`0600` permissions) and restores them into any `TokenAwareProvider` when `NewService` starts:

```mermaid
graph LR
  CLI1[CLI create] -->|saves RAT to| Store[state.json]
  Store -->|restored on startup by| Service[broker.NewService]
  Service -->|SetClientToken| DCR[dcr Driver]
  CLI2[CLI update or delete] --> Service
```

### 2. Keeping `pkg/broker` Free of Driver Imports

Notice `Service` accepts a minimal `ClientProvider` interface (plus optional `TokenAwareProvider` and `CapabilityProvider` type assertions) instead of importing `pkg/provider/dcr` or `pkg/provider/keycloak` directly—preventing circular Go package imports!

## Your Task

### 1. Create `<project-dir>/pkg/broker/store.go`

Implement `ClientTokenState`, `StateStore`, `NewStateStore(path)`, `Load()`, `Save(clientID, st)`, and `Delete(clientID)`.

### 2. Create `<project-dir>/pkg/broker/service.go`

Implement `ClientProvider`, `TokenAwareProvider`, `Service`, `NewService(p, store)`, `Ping`, `Create`, `Get`, `Update`, `Delete`, and `List`—validating specs, restoring saved DCR tokens on startup, saving rotated tokens after `Create`/`Get`/`Update`, and deleting token state on `Delete`.

### 3. Add Unit Tests in `<project-dir>/pkg/broker/service_test.go`

Prove that a second `Service` instance pointing at the same temp state file can `Get` and `Delete` a client created by the first `Service`.

## Verification

```bash
cd <project-dir>
go test -v ./pkg/broker/...
cd -
./steps/12-broker-service-state/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/broker/store.go`](../../solution/phase1/pkg/broker/store.go), [`service.go`](../../solution/phase1/pkg/broker/service.go), and [`service_test.go`](../../solution/phase1/pkg/broker/service_test.go).
