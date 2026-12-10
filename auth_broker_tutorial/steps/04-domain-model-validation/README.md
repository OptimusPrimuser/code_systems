# Step 04: Unified Domain Model & Validation

In this step, **you** design the protocol-agnostic Go types in `<project-dir>/pkg/broker/types.go` and write unit tests in `<project-dir>/pkg/broker/types_test.go`.

## Key Ideas

### 1. One Common Client Model Across Three Protocols

Instead of passing raw Keycloak JSON or raw XML everywhere, your broker accepts one **`ClientSpec`** and returns one **`ClientRecord`**:

```mermaid
graph LR
  Spec[ClientSpec] --> Val[Validate method]
  Val --> Prov[Provider Driver]
  Prov --> Rec[ClientRecord with ClientCredentials]
```

Each `ClientSpec` carries a `Protocol` (`oauth2`, `oidc`, or `saml`) and **exactly one** matching config pointer (`OAuth2`, `OIDC`, or `SAML`).

### 2. Typed Sentinel Errors

Using `errors.New(...)` sentinel variables lets callers check failures with `errors.Is(err, broker.ErrNotFound)` instead of brittle string matching. For example, in an unrelated storage package:

```go
var (
    ErrItemMissing = errors.New("item missing")
    ErrBadInput    = errors.New("bad input")
)

func checkName(n string) error {
    if n == "" {
        return fmt.Errorf("%w: name cannot be empty", ErrBadInput)
    }
    return nil
}
```

## Your Task

### 1. Create `<project-dir>/pkg/broker/types.go`

Define:
- `type Protocol string` and constants `ProtocolOAuth2 = "oauth2"`, `ProtocolOIDC = "oidc"`, `ProtocolSAML = "saml"`.
- Sentinel errors: `ErrNotFound`, `ErrAlreadyExists`, `ErrInvalidSpec`, `ErrUnsupportedProtocol`.
- Config structs:
  - `OAuth2Config` (`RedirectURIs`, `GrantTypes`, `Scopes`, `PublicClient`)
  - `OIDCConfig` (`RedirectURIs`, `PostLogoutURIs`, `GrantTypes`, `Scopes`, `PublicClient`, `IDTokenSignedRespAlg`)
  - `SAMLConfig` (`EntityID`, `ACSURL`, `SLOURL`, `NameIDFormat`, `CertificatePEM`)
- `ClientSpec` (`Name`, `Description`, `Protocol`, `*OAuth2`, `*OIDC`, `*SAML`).
- `ClientCredentials` (holding `ClientID`, `ClientSecret`, `IssuerURL`, `TokenEndpoint`, `AuthorizeEndpoint`, `JWKSURI`, `RegistrationURI`, `RegistrationToken`, `IdPEntityID`, `SSOURL`, `SLOURL`, `IdPCertificatePEM`, `IdPMetadataXML`).
- `ClientRecord` (`ID`, `ProviderID`, `Spec`, `Credentials`).
- `(s ClientSpec) Validate() error`:
  - Require non-empty `Name`.
  - Ensure `Protocol` matches the populated config block and forbids mixed blocks.
  - Require `RedirectURIs` (valid `http`/`https` URLs) for `authorization_code` or `implicit` grants, while allowing empty `RedirectURIs` for `client_credentials`.
  - For SAML, require non-empty `EntityID` and valid `http`/`https` `ACSURL` (and `SLOURL` if provided).
  - Wrap all validation failures with `ErrInvalidSpec`.

### 2. Create `<project-dir>/pkg/broker/types_test.go`

Write table-driven tests covering valid OAuth2 (`client_credentials`), valid OIDC (`authorization_code`), valid SAML, missing name, mixed config blocks, missing redirect URIs, and invalid URLs.

## Verification

```bash
cd <project-dir>
go test -v ./pkg/broker/...
cd -
./steps/04-domain-model-validation/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/broker/types.go`](../../solution/phase1/pkg/broker/types.go) and [`types_test.go`](../../solution/phase1/pkg/broker/types_test.go).
