# Step 10: SAML 2.0 Metadata XML Helpers (Pure Go)

In this step, **you** build `<project-dir>/pkg/samlmeta/samlmeta.go` using only Go's standard library (`encoding/xml`, `crypto/x509`, `encoding/pem`) to:
1. Build a SAML 2.0 Service Provider (`SPSSODescriptor`) metadata XML document.
2. Parse Keycloak's Identity Provider (`IDPSSODescriptor`) metadata XML to extract the SSO URL, SLO URL, EntityID, and signing certificate.
3. Generate self-signed X.509 certificates for SP testing.

## Key Ideas

### 1. SAML Metadata XML Structure

Both SPs and IdPs exchange configuration as `<EntityDescriptor>` XML documents:

```mermaid
graph LR
  SPInput[SP EntityID ACS SLO Cert] -->|BuildSPMetadataXML| SPXML[SPSSODescriptor XML]
  IdPXML[Keycloak IDPSSODescriptor XML] -->|ParseIdPMetadataXML| IdPStruct[SSO URL SLO URL PEM Cert]
```

### 2. Go `encoding/xml` Field Tags

Go's `encoding/xml` maps struct fields to XML elements and attributes using tags (`xml:"entityID,attr"` or `xml:"md:AssertionConsumerService"`). When *parsing* XML from an IdP that uses namespaces (`<md:IDPSSODescriptor>` or default `xmlns=...`), using the **local element name without a prefix** in Go tags (like `` `xml:"IDPSSODescriptor"` ``) matches regardless of which XML namespace prefix the IdP picked!

For example, in an unrelated XML parser:

```go
type Catalog struct {
    Name  string `xml:"name,attr"`
    Items []Item `xml:"Item"`
}
```

## Your Task

### 1. Create `<project-dir>/pkg/samlmeta/samlmeta.go`

Implement:
- `SPMetadataInput` (`EntityID`, `ACSURL`, `SLOURL`, `NameIDFormat`, `CertificatePEM`).
- `IdPMetadata` (`EntityID`, `SSOURL`, `SLOURL`, `CertificatePEM`, `RawXML`).
- `BuildSPMetadataXML(in SPMetadataInput) ([]byte, error)` — builds `<md:EntityDescriptor>` with `<md:SPSSODescriptor>`, `<md:AssertionConsumerService>` (`HTTP-POST`), optional `<md:SingleLogoutService>`, `<md:NameIDFormat>`, and optional `<md:KeyDescriptor use="signing">`.
- `ParseIdPMetadataXML(raw []byte) (*IdPMetadata, error)` — parses `entityID`, `SingleSignOnService`, `SingleLogoutService`, and base64 `X509Certificate` (re-encoded as PEM).
- `GenerateSelfSignedCert(commonName string) (certPEM, keyPEM string, err error)` — creates an RSA 2048-bit self-signed cert + key in PEM format.

### 2. Add Unit Tests in `<project-dir>/pkg/samlmeta/samlmeta_test.go`

Generate a test cert, build SP XML, assert required elements exist, and parse a sample IdP XML document.

## Verification

```bash
cd <project-dir>
go test -v ./pkg/samlmeta/...
cd -
./steps/10-saml-metadata-xml/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase1/pkg/samlmeta/samlmeta.go`](../../solution/phase1/pkg/samlmeta/samlmeta.go) and [`samlmeta_test.go`](../../solution/phase1/pkg/samlmeta/samlmeta_test.go).
