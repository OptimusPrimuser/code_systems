package samlmeta

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"encoding/xml"
	"fmt"
	"math/big"
	"strings"
	"time"
)

const (
	NameIDEmail      = "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
	NameIDPersistent = "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent"
	BindingHTTPPost  = "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
)

// SPMetadataInput describes a SAML 2.0 Service Provider for XML generation.
type SPMetadataInput struct {
	EntityID       string
	ACSURL         string
	SLOURL         string
	NameIDFormat   string
	CertificatePEM string
}

// IdPMetadata holds the parsed SAML 2.0 Identity Provider metadata values.
type IdPMetadata struct {
	EntityID       string
	SSOURL         string
	SLOURL         string
	CertificatePEM string
	RawXML         string
}

type spEntityDescriptor struct {
	XMLName         xml.Name        `xml:"md:EntityDescriptor"`
	XmlnsMD         string          `xml:"xmlns:md,attr"`
	XmlnsDS         string          `xml:"xmlns:ds,attr,omitempty"`
	EntityID        string          `xml:"entityID,attr"`
	SPSSODescriptor spSSODescriptor `xml:"md:SPSSODescriptor"`
}

type spSSODescriptor struct {
	AuthnRequestsSigned        bool                `xml:"AuthnRequestsSigned,attr"`
	WantAssertionsSigned       bool                `xml:"WantAssertionsSigned,attr"`
	ProtocolSupportEnumeration string              `xml:"protocolSupportEnumeration,attr"`
	KeyDescriptors             []spKeyDescriptor   `xml:"md:KeyDescriptor,omitempty"`
	SingleLogoutServices       []spEndpoint        `xml:"md:SingleLogoutService,omitempty"`
	NameIDFormat               string              `xml:"md:NameIDFormat,omitempty"`
	AssertionConsumerServices  []spIndexedEndpoint `xml:"md:AssertionConsumerService"`
}

type spKeyDescriptor struct {
	Use     string    `xml:"use,attr"`
	KeyInfo spKeyInfo `xml:"ds:KeyInfo"`
}

type spKeyInfo struct {
	X509Data spX509Data `xml:"ds:X509Data"`
}

type spX509Data struct {
	X509Certificate string `xml:"ds:X509Certificate"`
}

type spEndpoint struct {
	Binding  string `xml:"Binding,attr"`
	Location string `xml:"Location,attr"`
}

type spIndexedEndpoint struct {
	Binding   string `xml:"Binding,attr"`
	Location  string `xml:"Location,attr"`
	Index     int    `xml:"index,attr"`
	IsDefault bool   `xml:"isDefault,attr"`
}

type idpEntityDescriptorXML struct {
	EntityID         string               `xml:"entityID,attr"`
	IDPSSODescriptor *idpSSODescriptorXML `xml:"IDPSSODescriptor"`
}

type idpSSODescriptorXML struct {
	KeyDescriptors      []idpKeyDescriptorXML `xml:"KeyDescriptor"`
	SingleLogoutService []idpEndpointXML      `xml:"SingleLogoutService"`
	SingleSignOnService []idpEndpointXML      `xml:"SingleSignOnService"`
}

type idpKeyDescriptorXML struct {
	Use     string        `xml:"use,attr"`
	KeyInfo idpKeyInfoXML `xml:"KeyInfo"`
}

type idpKeyInfoXML struct {
	X509Data idpX509DataXML `xml:"X509Data"`
}

type idpX509DataXML struct {
	X509Certificate string `xml:"X509Certificate"`
}

type idpEndpointXML struct {
	Binding  string `xml:"Binding,attr"`
	Location string `xml:"Location,attr"`
}

// BuildSPMetadataXML constructs a SAML 2.0 Service Provider EntityDescriptor XML document.
func BuildSPMetadataXML(in SPMetadataInput) ([]byte, error) {
	if strings.TrimSpace(in.EntityID) == "" || strings.TrimSpace(in.ACSURL) == "" {
		return nil, fmt.Errorf("entityID and acsURL are required to build SAML SP metadata")
	}
	nameID := in.NameIDFormat
	if nameID == "" {
		nameID = NameIDEmail
	}

	desc := spEntityDescriptor{
		XmlnsMD:  "urn:oasis:names:tc:SAML:2.0:metadata",
		EntityID: in.EntityID,
		SPSSODescriptor: spSSODescriptor{
			AuthnRequestsSigned:        false,
			WantAssertionsSigned:       true,
			ProtocolSupportEnumeration: "urn:oasis:names:tc:SAML:2.0:protocol",
			NameIDFormat:               nameID,
			AssertionConsumerServices: []spIndexedEndpoint{
				{
					Binding:   BindingHTTPPost,
					Location:  in.ACSURL,
					Index:     1,
					IsDefault: true,
				},
			},
		},
	}

	if in.SLOURL != "" {
		desc.SPSSODescriptor.SingleLogoutServices = []spEndpoint{
			{
				Binding:  BindingHTTPPost,
				Location: in.SLOURL,
			},
		}
	}

	if strings.TrimSpace(in.CertificatePEM) != "" {
		b64, err := stripPEMToBase64(in.CertificatePEM)
		if err != nil {
			return nil, fmt.Errorf("invalid SP certificate PEM: %w", err)
		}
		desc.XmlnsDS = "http://www.w3.org/2000/09/xmldsig#"
		desc.SPSSODescriptor.AuthnRequestsSigned = true
		desc.SPSSODescriptor.KeyDescriptors = []spKeyDescriptor{
			{
				Use: "signing",
				KeyInfo: spKeyInfo{
					X509Data: spX509Data{X509Certificate: b64},
				},
			},
		}
	}

	raw, err := xml.MarshalIndent(desc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), raw...), nil
}

// ParseIdPMetadataXML extracts EntityID, SSO/SLO URLs, and signing certificate from IdP metadata XML.
func ParseIdPMetadataXML(raw []byte) (*IdPMetadata, error) {
	var doc idpEntityDescriptorXML
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse SAML IdP metadata XML: %w", err)
	}
	if doc.EntityID == "" || doc.IDPSSODescriptor == nil {
		return nil, fmt.Errorf("invalid SAML IdP metadata XML: missing entityID or IDPSSODescriptor")
	}

	out := &IdPMetadata{
		EntityID: doc.EntityID,
		RawXML:   string(raw),
	}

	for _, sso := range doc.IDPSSODescriptor.SingleSignOnService {
		if out.SSOURL == "" || sso.Binding == BindingHTTPPost {
			out.SSOURL = sso.Location
			if sso.Binding == BindingHTTPPost {
				break
			}
		}
	}
	for _, slo := range doc.IDPSSODescriptor.SingleLogoutService {
		if out.SLOURL == "" || slo.Binding == BindingHTTPPost {
			out.SLOURL = slo.Location
			if slo.Binding == BindingHTTPPost {
				break
			}
		}
	}
	for _, kd := range doc.IDPSSODescriptor.KeyDescriptors {
		certBody := strings.Join(strings.Fields(kd.KeyInfo.X509Data.X509Certificate), "")
		if certBody == "" {
			continue
		}
		if kd.Use == "" || kd.Use == "signing" {
			der, err := base64.StdEncoding.DecodeString(certBody)
			if err == nil {
				out.CertificatePEM = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
				break
			}
		}
	}
	return out, nil
}

// GenerateSelfSignedCert creates a PEM-encoded self-signed X.509 certificate and private key for SAML SP testing.
func GenerateSelfSignedCert(commonName string) (certPEM string, keyPEM string, err error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	if err != nil {
		return "", "", err
	}
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: commonName},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}
	certBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyBytes := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return string(certBytes), string(keyBytes), nil
}

func stripPEMToBase64(certPEM string) (string, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil || block.Type != "CERTIFICATE" {
		return "", fmt.Errorf("expected CERTIFICATE PEM block")
	}
	return base64.StdEncoding.EncodeToString(block.Bytes), nil
}
