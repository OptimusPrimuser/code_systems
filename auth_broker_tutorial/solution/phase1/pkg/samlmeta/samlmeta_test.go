package samlmeta_test

import (
	"strings"
	"testing"

	"example.com/auth-broker/pkg/samlmeta"
)

func TestBuildAndParseSAMLMetadata(t *testing.T) {
	certPEM, _, err := samlmeta.GenerateSelfSignedCert("sp.example.com")
	if err != nil {
		t.Fatalf("GenerateSelfSignedCert failed: %v", err)
	}

	spXML, err := samlmeta.BuildSPMetadataXML(samlmeta.SPMetadataInput{
		EntityID:       "urn:example:sp",
		ACSURL:         "https://sp.example.com/saml/acs",
		SLOURL:         "https://sp.example.com/saml/slo",
		NameIDFormat:   samlmeta.NameIDEmail,
		CertificatePEM: certPEM,
	})
	if err != nil {
		t.Fatalf("BuildSPMetadataXML failed: %v", err)
	}

	xmlStr := string(spXML)
	for _, want := range []string{"EntityDescriptor", "SPSSODescriptor", "urn:example:sp", "https://sp.example.com/saml/acs", "X509Certificate"} {
		if !strings.Contains(xmlStr, want) {
			t.Fatalf("SP XML missing %q:\n%s", want, xmlStr)
		}
	}

	sampleIdPXML := `<?xml version="1.0" encoding="UTF-8"?>
<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata" entityID="http://localhost:8080/realms/broker-demo">
  <IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
    <KeyDescriptor use="signing">
      <KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#">
        <X509Data>
          <X509Certificate>` + strings.ReplaceAll(strings.Split(strings.Split(certPEM, "-----BEGIN CERTIFICATE-----")[1], "-----END CERTIFICATE-----")[0], "\n", "") + `</X509Certificate>
        </X509Data>
      </KeyInfo>
    </KeyDescriptor>
    <SingleLogoutService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="http://localhost:8080/realms/broker-demo/protocol/saml"/>
    <SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="http://localhost:8080/realms/broker-demo/protocol/saml"/>
  </IDPSSODescriptor>
</EntityDescriptor>`

	idp, err := samlmeta.ParseIdPMetadataXML([]byte(sampleIdPXML))
	if err != nil {
		t.Fatalf("ParseIdPMetadataXML failed: %v", err)
	}
	if idp.EntityID != "http://localhost:8080/realms/broker-demo" {
		t.Fatalf("unexpected IdP EntityID: %q", idp.EntityID)
	}
	if idp.SSOURL == "" || !strings.Contains(idp.CertificatePEM, "BEGIN CERTIFICATE") {
		t.Fatalf("expected SSOURL and PEM cert, got %+v", idp)
	}
}
