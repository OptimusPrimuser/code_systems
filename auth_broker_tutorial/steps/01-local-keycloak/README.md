# Step 01: Start Local Keycloak Container

In Phases 0–2, your Go broker will talk to a real Identity Provider running locally on port `8080`: **Keycloak** (`quay.io/keycloak/keycloak:26.0`).

## Key Ideas

1. **Keycloak Realms**: A *realm* in Keycloak is an isolated tenant (its own users, OAuth2/OIDC clients, SAML clients, and signing keys). Keycloak boots with a built-in `master` realm for admin login, and our setup creates a dedicated **`broker-demo`** realm for the broker's clients.
2. **Bootstrap Admin vs. Initial Access Token**:
   - The **admin username/password** (`admin` / `admin`) lets the `keycloak` driver call Keycloak's Admin REST API.
   - An **Initial Access Token (IAT)** lets the standards-based `dcr` driver call RFC 7591 registration without needing admin credentials.

## Automated Setup & Verification

Run `apply.sh` to start the container and create the `broker-demo` realm, then verify with `test.sh`:

```bash
./steps/01-local-keycloak/apply.sh
./steps/01-local-keycloak/test.sh
```

> **Port 8080 busy?** Pass `KEYCLOAK_URL=http://127.0.0.1:8085` if port `8080` is already bound on your machine.
