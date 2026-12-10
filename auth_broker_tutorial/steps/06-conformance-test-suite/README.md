# Step 06: Shared Provider Conformance Test Suite

In this step, **you** build a reusable **Conformance Test Suite** (`pkg/providertest/conformance.go`) and run it against your `inmemory` driver. Every new driver you build later (`dcr`, `keycloak`, or Okta/Auth0 in the future) will run this exact same suite.

## Key Ideas

### 1. Contract Testing Across Drivers

Instead of writing separate CRUD test assertions in every driver package, write **one** `RunConformance(t *testing.T, p provider.Provider)` function that inspects `p.Capabilities()` and runs subtests (`t.Run(...)`) for each supported protocol:

```mermaid
graph LR
  Suite[providertest RunConformance] -->|runs against| Mem[inmemory]
  Suite -->|runs against| DCR[dcr - OAuth2 and OIDC]
  Suite -->|runs against| KC[keycloak - OAuth2 OIDC SAML]
```

### 2. Clean Cleanup with `t.Cleanup` & Unique IDs

When tests run against a live Keycloak server, an interrupted test could leave leftover clients behind unless you register cleanup and use unique suffixes (such as `time.Now().UnixNano()`):

```go
func TestWidgetLifecycle(t *testing.T) {
    id := createWidget("w-" + fmt.Sprint(time.Now().UnixNano()))
    t.Cleanup(func() { _ = deleteWidget(id) })
    // assertions...
}
```

## Your Task

### 1. Create `<project-dir>/pkg/providertest/conformance.go`

Implement `RunConformance(t *testing.T, p provider.Provider)`:
- Call `t.Helper()` and verify `p.Ping(ctx)` succeeds.
- If `p.Capabilities().Supports(broker.ProtocolOAuth2)`: test Create, Get, Update (for example updating `Name` and checking the returned `Spec.Name`), Delete, and confirm `GetClient` returns `broker.ErrNotFound` afterward.
- If `p.Capabilities().Supports(broker.ProtocolOIDC)`: test Create, Get, Update (updating `RedirectURIs`), Delete, and confirm `ErrNotFound`.
- If `p.Capabilities().Supports(broker.ProtocolSAML)`: test Create (verifying `IdPMetadataXML` and `SSOURL` are populated), Update (`ACSURL`), Delete, and confirm `ErrNotFound`.
- Verify `GetClient` and `DeleteClient` for a non-existent ID return `broker.ErrNotFound`.

### 2. Create `<project-dir>/pkg/provider/inmemory/inmemory_test.go`

Write `TestInMemoryConformance(t *testing.T)` calling `providertest.RunConformance(t, inmemory.New())`.

## Verification

```bash
cd <project-dir>
go test -v ./pkg/provider/inmemory/...
cd -
./steps/06-conformance-test-suite/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/providertest/conformance.go`](../../solution/phase1/pkg/providertest/conformance.go) and [`inmemory_test.go`](../../solution/phase1/pkg/provider/inmemory/inmemory_test.go).
