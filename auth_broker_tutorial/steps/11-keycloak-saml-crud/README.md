# Step 11: Add SAML 2.0 CRUD to the Keycloak Driver

Now connect `<project-dir>/pkg/samlmeta` to `<project-dir>/pkg/provider/keycloak/keycloak.go` so your Keycloak driver supports **all three protocols**: OAuth 2.0, OIDC, **and SAML 2.0**.

## Key Ideas

### 1. Converting SAML SP XML via Keycloak's Converter Endpoint

Keycloak provides a built-in helper endpoint:
`POST /admin/realms/{realm}/client-description-converter`

Send your `samlmeta.BuildSPMetadataXML(...)` bytes with `Content-Type: application/xml`, and Keycloak returns a ready-to-save `ClientRepresentation` JSON (`protocol: "saml"`, `clientId`, signing settings). Merge your `managed-by`, `broker.saml.acs`, `broker.saml.slo`, and `broker.saml.nameid` attributes onto it, then `POST` or `PUT` to `/admin/realms/{realm}/clients`.

```mermaid
graph LR
  Spec[ClientSpec SAML] -->|BuildSPMetadataXML| XML[SP EntityDescriptor XML]
  XML -->|POST client-description-converter| Rep[Keycloak Client JSON]
  Rep -->|POST or PUT clients| KC[Saved SAML Client]
  KC -->|GET protocol/saml/descriptor| IdPXML[ParseIdPMetadataXML]
  IdPXML --> Creds[ClientCredentials with SSO URL and PEM Cert]
```

### 2. Returning IdP Metadata on `Create` & `Get`

When `toClientRecord` builds a `ClientRecord` for a `saml` client, fetch `GET /realms/{realm}/protocol/saml/descriptor`, parse it with `samlmeta.ParseIdPMetadataXML`, and fill `Credentials.IdPEntityID`, `SSOURL`, `SLOURL`, `IdPCertificatePEM`, and `IdPMetadataXML`.

## Your Task

1. Update `Capabilities()` in `pkg/provider/keycloak/keycloak.go` to include `broker.ProtocolSAML`.
2. Handle `broker.ProtocolSAML` in `specToKCClient` (using `samlmeta.BuildSPMetadataXML` + `/client-description-converter`) and `toClientRecord` (fetching `/protocol/saml/descriptor` + `samlmeta.ParseIdPMetadataXML`).
3. Update `newMockKeycloakServer` in `keycloak_test.go` to handle `/client-description-converter` and `/protocol/saml/descriptor` so `providertest.RunConformance` exercises OAuth2, OIDC, and SAML end-to-end.

## Verification

```bash
./steps/11-keycloak-saml-crud/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/provider/keycloak/keycloak.go`](../../solution/phase1/pkg/provider/keycloak/keycloak.go) and [`keycloak_test.go`](../../solution/phase1/pkg/provider/keycloak/keycloak_test.go).
