# Identity Protocols Primer (OAuth 2.0, OIDC, DCR & SAML 2.0)

Before writing a single line of Go or Kubernetes code, it helps to build a clear mental model of the three identity protocols our broker manages—and **why** they look different on the wire.

---

## 1. Control-Plane Broker vs. Data-Plane Proxy

In identity systems, the word **"broker"** means two different jobs:

- **Data-plane broker (login proxy)**: sits in the user's browser login path at runtime (like a translator passing messages back and forth during sign-in).
- **Control-plane broker (registration broker)**: sits *ahead* of login time. It lets apps ask one service to **Create, Read, Update, and Delete (CRUD)** their client registrations in *any* Identity Provider (IdP), and hands back the credentials or metadata the app needs.

Think of the difference like **a travel agent booking your hotel** (control plane) versus **a hotel front desk checking you in every night** (data plane). Our `auth-broker` is a **control-plane registration broker**.

```mermaid
graph LR
  App[Your Application] -->|1 asks broker to register client| Broker[Auth Broker]
  Broker -->|2 creates client via API| IdP[Identity Provider - Keycloak]
  IdP -->|3 returns client ID secret or XML| Broker
  Broker -->|4 saves credentials| App
  User[End User] -->|5 logs in directly later| IdP
```

---

## 2. OAuth 2.0 (Authorization)

**OAuth 2.0** answers one question: *"What is this app allowed to access?"*

Instead of giving App A your password to talk to API B, you register App A with an Identity Provider so it can request short-lived **access tokens**.

Key building blocks when registering an OAuth 2.0 client:

| Field | Plain Meaning |
| --- | --- |
| `client_id` | Public name/ID of the app (like a username for an application) |
| `client_secret` | Password for confidential backend apps (empty for public browser/mobile apps) |
| `grant_types` | How the app gets tokens (`authorization_code` for user logins, `client_credentials` for machine-to-machine) |
| `redirect_uris` | Exact allow-listed URLs where the IdP is allowed to send the user back after approval |
| `scopes` | Permissions the app may ask for (`read:orders`, `write:reports`) |

---

## 3. OpenID Connect / OIDC (Authentication on Top of OAuth 2.0)

OAuth 2.0 only gives an app an access token for an API—it doesn't tell the app **who the user is**. **OIDC** adds a thin identity layer directly on top of OAuth 2.0:

- Adding the `openid` scope tells the IdP to also issue an **ID Token** (a signed JSON Web Token / JWT containing the user's ID, email, and name).
- Every OIDC provider publishes a standard JSON directory at `/.well-known/openid-configuration` (called **OIDC Discovery**). Any tool can fetch that single URL to find:
  - `issuer`
  - `authorization_endpoint`
  - `token_endpoint`
  - `registration_endpoint` (for Dynamic Client Registration!)
  - `jwks_uri` (public keys used to verify tokens)

---

## 4. Dynamic Client Registration (RFC 7591 & RFC 7592)

Normally, you register OAuth2/OIDC apps by clicking around an IdP's admin UI. **Dynamic Client Registration (DCR)** replaces manual clicks with a **standardized HTTP REST API**:

- **RFC 7591 (Create)**: `POST <registration_endpoint>` with client metadata (`redirect_uris`, `grant_types`, `client_name`).
  - Often requires an **Initial Access Token (IAT)**—a permission slip minted by the IdP admin allowing callers to register new clients.
  - Returns the new `client_id`, `client_secret`, and a per-client **`registration_access_token`** + `registration_client_uri`.
- **RFC 7592 (Read / Update / Delete)**:
  - `GET <registration_client_uri>` — read current client registration
  - `PUT <registration_client_uri>` — update redirect URIs, name, or scopes (note: the IdP may rotate and return a new `registration_access_token`!)
  - `DELETE <registration_client_uri>` — delete the client

```mermaid
graph LR
  Broker -->|POST with IAT| Reg[registration_endpoint]
  Reg -->|returns client_id secret and RAT| Broker
  Broker -->|GET PUT DELETE with RAT| ClientURL[registration_client_uri]
```

**Why this matters for our broker:** One generic `dcr` driver works against *any* IdP that implements RFC 7591/7592 (Keycloak, Ory Hydra, Auth0, Okta, Authentik) without vendor-specific code.

---

## 5. SAML 2.0 (XML-Based Enterprise SSO)

**SAML 2.0** solves single sign-on like OIDC, but predates JSON/REST—it uses **signed XML documents** instead of JSON tokens.

- **Identity Provider (IdP)**: the login server (Keycloak) that holds user accounts.
- **Service Provider (SP)**: your application that trusts the IdP to authenticate users.

Key SAML registration concepts:

| Term | Plain Meaning |
| --- | --- |
| **Entity ID** | Unique URI/name identifying an SP or IdP (e.g., `urn:example:my-app`) |
| **ACS URL** | Assertion Consumer Service URL — where the IdP posts the signed SAML login response (like OIDC's `redirect_uri`) |
| **SLO URL** | Single Logout URL — where logout notifications are sent |
| **NameID Format** | What identifier format the IdP puts in the assertion (email, persistent ID, transient) |
| **X.509 Certificate** | Public certificate used to verify signatures (SP cert for signed requests, IdP cert for verifying assertions) |
| **Metadata XML** | A standard `<EntityDescriptor>` XML file describing either an SP (`SPSSODescriptor`) or an IdP (`IDPSSODescriptor`) |

### Why SAML Needs Provider-Specific Drivers

Unlike OAuth2/OIDC (which have RFC 7591/7592), **SAML 2.0 has no universal REST CRUD API**. Every IdP manages SAML apps through its own admin API, even though the **Metadata XML payload** itself is standardized.

That is why our broker defines one common **`Provider` Go interface**:
- **`dcr` driver**: handles OAuth 2.0 + OIDC via RFC 7591/7592 for any standards-compliant IdP.
- **`keycloak` driver**: handles OAuth 2.0, OIDC, **and SAML 2.0** using Keycloak's Admin REST API + standard SAML Metadata XML.
- Future drivers (Okta, Entra ID, Auth0) plug into the exact same interface without changing the CLI or Kubernetes Operator.

---

[Back to Tutorial Overview](README.md) | [Continue to Step 00: Prerequisites](steps/00-prerequisites/README.md)
