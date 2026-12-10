# Step 05: `Provider` Interface, Registry & In-Memory Driver

In this step, **you** define the pluggable **`Provider` interface** and **`Registry`** in `<project-dir>/pkg/provider/provider.go`, plus a thread-safe **`inmemory`** driver in `<project-dir>/pkg/provider/inmemory/inmemory.go`.

## Key Ideas

### 1. Decoupling the Broker from Specific Identity Providers

Think of `Provider` like a universal power adapter: the CLI and Kubernetes Operator speak to `Provider`, while each driver (`dcr`, `keycloak`, `inmemory`) translates those calls to its own backend:

```mermaid
graph LR
  Caller[Broker Service or Operator] --> Iface[Provider Interface]
  Iface --> Mem[inmemory Driver]
  Iface --> DCR[dcr Driver]
  Iface --> KC[keycloak Driver]
```

Because **not every provider supports every protocol** (for instance, `dcr` supports OAuth2 and OIDC, but not SAML 2.0), each driver advertises what it supports via `Capabilities() Capabilities`.

### 2. Thread-Safe Registry & In-Memory Store

Both the CLI and Kubernetes Operator may call a provider from multiple goroutines, so protect shared maps with `sync.RWMutex`. For example, on an unrelated cache:

```go
type MemoryCache struct {
    mu    sync.RWMutex
    items map[string]string
}

func (c *MemoryCache) Get(k string) (string, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    v, ok := c.items[k]
    return v, ok
}
```

And remember to **clone slices/pointers** inside `inmemory` so callers mutating a returned `ClientRecord` cannot silently mutate stored state.

## Your Task

### 1. Create `<project-dir>/pkg/provider/provider.go`

- `Capabilities` struct with `Protocols []broker.Protocol` and `(c Capabilities) Supports(p broker.Protocol) bool`.
- `Provider` interface:
  - `Name() string`
  - `Capabilities() Capabilities`
  - `Ping(ctx context.Context) error`
  - `CreateClient(ctx context.Context, spec broker.ClientSpec) (*broker.ClientRecord, error)`
  - `GetClient(ctx context.Context, id string) (*broker.ClientRecord, error)`
  - `UpdateClient(ctx context.Context, id string, spec broker.ClientSpec) (*broker.ClientRecord, error)`
  - `DeleteClient(ctx context.Context, id string) error`
  - `ListClients(ctx context.Context) ([]broker.ClientRecord, error)`
- `type Factory func(cfg map[string]string) (Provider, error)`
- `Registry` with `NewRegistry()`, `Register(kind, fn)`, `Build(kind, cfg)`, and `Names()`.

### 2. Create `<project-dir>/pkg/provider/inmemory/inmemory.go`

- Implement `Provider` supporting `oauth2`, `oidc`, and `saml`.
- On `CreateClient`: validate `spec`, return `broker.ErrAlreadyExists` on duplicate `spec.Name`, use `spec.SAML.EntityID` as the ID for SAML (or `spec.Name` for OAuth2/OIDC), and generate deterministic mock secrets/endpoints/SAML XML.
- On `GetClient` / `UpdateClient` / `DeleteClient`: return `broker.ErrNotFound` when missing.

## Verification

```bash
cd <project-dir>
go test -v ./pkg/provider/...
cd -
./steps/05-provider-interface-inmemory/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/provider/provider.go`](../../solution/phase1/pkg/provider/provider.go) and [`inmemory.go`](../../solution/phase1/pkg/provider/inmemory/inmemory.go).
