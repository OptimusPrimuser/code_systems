# Step 09: Keycloak Admin REST Driver (OAuth2 & OIDC)

While `dcr` works across any RFC 7591 IdP, it cannot choose custom `client_id` names in Keycloak, read Keycloak descriptions, or manage SAML 2.0. In this step, **you** implement `<project-dir>/pkg/provider/keycloak/keycloak.go` for OAuth2 and OIDC using Keycloak's Admin REST API.

## Key Ideas

### 1. Admin Token Caching & Refresh

Keycloak's Admin REST API requires a short-lived bearer token fetched from:
`POST /realms/master/protocol/openid-connect/token` (`grant_type=password`, `client_id=admin-cli`).
Cache that token with its `expires_in` timestamp (refreshing 15 seconds early) so `Reconcile` loops don't log in on every single request.

### 2. Protocol `clientId` vs. Keycloak Internal `id` (UUID)

Keycloak gives every client **two** identifiers:
- `clientId`: the human/OAuth identifier (like `"my-web-app"`).
- `id`: an internal server-generated UUID used in REST paths (`/admin/realms/{realm}/clients/{id}`).

To look up, update, or delete by `clientId`, first query `GET /admin/realms/{realm}/clients?clientId=<id>` to resolve its internal UUID, then call `PUT /clients/{uuid}`, `DELETE /clients/{uuid}`, or `GET /clients/{uuid}/client-secret`.

```mermaid
graph LR
  CID[Lookup clientId] -->|GET clients?clientId=...| UUID[Resolve internal UUID]
  UUID --> Secret[GET clients/UUID/client-secret]
  UUID --> Update[PUT clients/UUID]
  UUID --> Delete[DELETE clients/UUID]
```

### 3. Preserving Protocol & Scopes with `attributes`

Tag managed clients with `attributes["managed-by"] = "auth-broker"` (so `ListClients` skips Keycloak's built-in system clients like `account` and `admin-cli`) and store `broker.protocol` + `broker.scopes` so `GetClient` round-trips cleanly.

## Your Task

### 1. Create `<project-dir>/pkg/provider/keycloak/keycloak.go`

Implement:
- `Config` (`BaseURL`, `Realm`, `AdminRealm`, `ClientID`, `Username`, `Password`, `HTTPClient`), `New(cfg)`, `NewFromMap(cfg)`.
- Token caching in `getToken(ctx)`.
- `Ping(ctx)` checking `GET /admin/realms/{realm}`.
- `CreateClient`, `GetClient`, `UpdateClient`, `DeleteClient`, `ListClients` for `oauth2` and `oidc`.
- Fetch confidential client secrets from `GET /admin/realms/{realm}/clients/{uuid}/client-secret`.

### 2. Create `<project-dir>/pkg/provider/keycloak/keycloak_test.go`

Run `providertest.RunConformance` against an `httptest.Server` mock (and against live Keycloak when `KEYCLOAK_URL` is set).

## Verification

```bash
./steps/09-keycloak-admin-oauth-oidc/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/provider/keycloak/keycloak.go`](../../solution/phase1/pkg/provider/keycloak/keycloak.go) and [`keycloak_test.go`](../../solution/phase1/pkg/provider/keycloak/keycloak_test.go).
