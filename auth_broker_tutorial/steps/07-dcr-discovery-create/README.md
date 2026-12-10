# Step 07: OIDC Discovery & RFC 7591 Client Creation (`dcr`)

In this step, **you** start building the generic Dynamic Client Registration driver in `<project-dir>/pkg/provider/dcr/dcr.go`—implementing OIDC/OAuth2 discovery and RFC 7591 `CreateClient`.

## Key Ideas

### 1. Discovery First, Then Register

Instead of hardcoding URLs, the `dcr` driver only needs the **`IssuerURL`** (like `http://127.0.0.1:8080/realms/broker-demo`). It fetches `/.well-known/openid-configuration` (falling back to `/.well-known/oauth-authorization-server` on 404) and caches `registration_endpoint`, `token_endpoint`, `authorization_endpoint`, and `jwks_uri`.

```mermaid
graph LR
  New[dcr.New with IssuerURL and IAT] --> Disc[GET /.well-known/openid-configuration]
  Disc --> RegEP[Find registration_endpoint]
  RegEP -->|POST with Bearer IAT| Create[RFC 7591 Client Created]
```

### 2. RFC 7591 Payload Nuances

- **`response_types`**: Set `["code"]` when `authorization_code` is in `grant_types`; set an empty slice `[]` for pure `client_credentials` clients (Keycloak rejects `response_types: ["code"]` when `authorization_code` isn't enabled).
- **`token_endpoint_auth_method`**: `"none"` for public clients, `"client_secret_basic"` for confidential clients.
- **`scope`**: Space-separated string (always ensure `"openid"` is included for `oidc` clients).
- **Save the returned `registration_access_token` and `registration_client_uri`**: You will need both in Step 08 for `GET`, `PUT`, and `DELETE`!

## Your Task

### 1. Create `<project-dir>/pkg/provider/dcr/dcr.go`

Implement:
- `DiscoveryDocument`, `Config` (`IssuerURL`, `InitialAccessToken`, `HTTPClient`), `New(cfg)`, `NewFromMap(cfg)`.
- `Name() string` (`"dcr"`) and `Capabilities()` (supporting `ProtocolOAuth2` and `ProtocolOIDC`, **not** `ProtocolSAML`).
- `Discover(ctx) (*DiscoveryDocument, error)` and `Ping(ctx) error`.
- `CreateClient(ctx, spec)`:
  - Validate `spec` and reject unsupported protocols with `broker.ErrUnsupportedProtocol`.
  - Send RFC 7591 `POST` to `doc.RegistrationEndpoint` with `Authorization: Bearer <InitialAccessToken>`.
  - Store the returned `registration_access_token` and `registration_client_uri` in an internal mutex-protected session map, and return `broker.ClientRecord`.
- Stub `GetClient`, `UpdateClient`, `DeleteClient`, `ListClients` temporarily if you want to compile now and fill them in during Step 08.

### 2. Add `httptest` Tests in `<project-dir>/pkg/provider/dcr/dcr_test.go`

Verify discovery, OAuth2/OIDC creation, and that SAML returns an error.

## Verification

```bash
cd <project-dir>
go test -v ./pkg/provider/dcr/...
cd -
./steps/07-dcr-discovery-create/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/provider/dcr/dcr.go`](../../solution/phase1/pkg/provider/dcr/dcr.go) and [`dcr_test.go`](../../solution/phase1/pkg/provider/dcr/dcr_test.go).
