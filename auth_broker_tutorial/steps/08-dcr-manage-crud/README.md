# Step 08: RFC 7592 Dynamic Client Management (`Get`, `Update`, `Delete`)

In this step, **you** complete the `dcr` driver in `<project-dir>/pkg/provider/dcr/dcr.go` so it supports full CRUD and passes the Step 06 Conformance Suite against **both** mock HTTP servers and live Keycloak!

## Key Ideas

### 1. Per-Client Registration Access Tokens & Token Rotation

Unlike RFC 7591 `POST` (which uses the shared Initial Access Token), RFC 7592 `GET`, `PUT`, and `DELETE` target `registration_client_uri` using that client's own **`registration_access_token`**.

Many IdPs—including Keycloak—**rotate** `registration_access_token` on `GET` and `PUT` responses. If you don't overwrite your cached token with the new one returned in the JSON body, the very next `PUT` or `DELETE` fails with `401 Unauthorized`:

```mermaid
graph LR
  POST[POST create with IAT] -->|returns RAT v1| Save1[Save RAT v1]
  Save1 --> PUT[PUT update with RAT v1]
  PUT -->|returns RAT v2| Save2[Overwrite with RAT v2]
  Save2 --> DEL[DELETE with RAT v2]
```

### 2. Exposing `SetClientToken` for Stateless CLI Runs

When a CLI command exits, in-memory maps vanish. Adding `SetClientToken(clientID, token, regURI string)` lets `pkg/broker.Service` restore saved tokens from disk before calling `GetClient`, `UpdateClient`, or `DeleteClient`.

## Your Task

### 1. Complete `<project-dir>/pkg/provider/dcr/dcr.go`

Implement:
- `SetClientToken(clientID, token, regURI string)` and `ClientToken(clientID string) (token, regURI string, ok bool)`.
- `GetClient(ctx, id)`: `GET <registration_client_uri>` with `Authorization: Bearer <registration_access_token>`. Update stored token if rotated; return `broker.ErrNotFound` if missing or 404.
- `UpdateClient(ctx, id, spec)`: `PUT <registration_client_uri>` including `client_id: id` in the JSON payload. Capture any rotated token from the response.
- `DeleteClient(ctx, id)`: `DELETE <registration_client_uri>` and remove the session from the map.
- `ListClients(ctx)`: fetch records for known session IDs.

### 2. Wire Conformance & Live Keycloak Tests in `dcr_test.go`

- Run `providertest.RunConformance(t, p)` against an `httptest.Server` mock that rotates tokens on `PUT`.
- Add a live test (gated on `KEYCLOAK_URL` and `KEYCLOAK_IAT` environment variables) running `providertest.RunConformance` directly against your local Keycloak container.

## Verification

Run the check script (if local Keycloak from Step 01 is running, `test.sh` mints an IAT and runs live conformance automatically):

```bash
./steps/08-dcr-manage-crud/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/provider/dcr/dcr.go`](../../solution/phase1/pkg/provider/dcr/dcr.go) and [`dcr_test.go`](../../solution/phase1/pkg/provider/dcr/dcr_test.go).
