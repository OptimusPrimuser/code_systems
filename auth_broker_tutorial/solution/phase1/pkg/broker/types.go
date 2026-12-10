package broker

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Protocol identifies the identity/authorization protocol of a managed client.
type Protocol string

const (
	ProtocolOAuth2 Protocol = "oauth2"
	ProtocolOIDC   Protocol = "oidc"
	ProtocolSAML   Protocol = "saml"
)

var (
	// ErrNotFound indicates the requested client does not exist at the provider.
	ErrNotFound = errors.New("client not found")
	// ErrAlreadyExists indicates a client with the same identifier already exists.
	ErrAlreadyExists = errors.New("client already exists")
	// ErrInvalidSpec indicates client specification validation failed.
	ErrInvalidSpec = errors.New("invalid client spec")
	// ErrUnsupportedProtocol indicates the target provider does not support the protocol.
	ErrUnsupportedProtocol = errors.New("unsupported protocol")
)

// OAuth2Config holds OAuth 2.0 client settings.
type OAuth2Config struct {
	RedirectURIs []string `json:"redirectURIs,omitempty"`
	GrantTypes   []string `json:"grantTypes,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
	PublicClient bool     `json:"publicClient,omitempty"`
}

// OIDCConfig holds OpenID Connect client settings.
type OIDCConfig struct {
	RedirectURIs         []string `json:"redirectURIs,omitempty"`
	PostLogoutURIs       []string `json:"postLogoutURIs,omitempty"`
	GrantTypes           []string `json:"grantTypes,omitempty"`
	Scopes               []string `json:"scopes,omitempty"`
	PublicClient         bool     `json:"publicClient,omitempty"`
	IDTokenSignedRespAlg string   `json:"idTokenSignedResponseAlg,omitempty"`
}

// SAMLConfig holds SAML 2.0 Service Provider settings.
type SAMLConfig struct {
	EntityID       string `json:"entityID"`
	ACSURL         string `json:"acsURL"`
	SLOURL         string `json:"sloURL,omitempty"`
	NameIDFormat   string `json:"nameIDFormat,omitempty"`
	CertificatePEM string `json:"certificatePEM,omitempty"`
}

// ClientSpec is the protocol-agnostic desired state for a client registration.
type ClientSpec struct {
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	Protocol    Protocol      `json:"protocol"`
	OAuth2      *OAuth2Config `json:"oauth2,omitempty"`
	OIDC        *OIDCConfig   `json:"oidc,omitempty"`
	SAML        *SAMLConfig   `json:"saml,omitempty"`
}

// ClientCredentials holds generated credentials and protocol endpoints returned by a provider.
type ClientCredentials struct {
	ClientID          string `json:"clientID,omitempty"`
	ClientSecret      string `json:"clientSecret,omitempty"`
	IssuerURL         string `json:"issuerURL,omitempty"`
	TokenEndpoint     string `json:"tokenEndpoint,omitempty"`
	AuthorizeEndpoint string `json:"authorizeEndpoint,omitempty"`
	JWKSURI           string `json:"jwksURI,omitempty"`
	RegistrationURI   string `json:"registrationURI,omitempty"`
	RegistrationToken string `json:"registrationToken,omitempty"`
	IdPEntityID       string `json:"idpEntityID,omitempty"`
	SSOURL            string `json:"ssoURL,omitempty"`
	SLOURL            string `json:"sloURL,omitempty"`
	IdPCertificatePEM string `json:"idpCertificatePEM,omitempty"`
	IdPMetadataXML    string `json:"idpMetadataXML,omitempty"`
}

// ClientRecord represents a registered client along with its credentials and metadata.
type ClientRecord struct {
	ID          string            `json:"id"`
	ProviderID  string            `json:"providerID,omitempty"`
	Spec        ClientSpec        `json:"spec"`
	Credentials ClientCredentials `json:"credentials"`
}

// Validate checks that ClientSpec is complete and internally consistent.
func (s ClientSpec) Validate() error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidSpec)
	}

	switch s.Protocol {
	case ProtocolOAuth2:
		if s.OAuth2 == nil {
			return fmt.Errorf("%w: oauth2 config is required when protocol is oauth2", ErrInvalidSpec)
		}
		if s.OIDC != nil || s.SAML != nil {
			return fmt.Errorf("%w: only oauth2 config may be set for oauth2 protocol", ErrInvalidSpec)
		}
		return validateOAuthOrOIDC(s.OAuth2.GrantTypes, s.OAuth2.RedirectURIs)
	case ProtocolOIDC:
		if s.OIDC == nil {
			return fmt.Errorf("%w: oidc config is required when protocol is oidc", ErrInvalidSpec)
		}
		if s.OAuth2 != nil || s.SAML != nil {
			return fmt.Errorf("%w: only oidc config may be set for oidc protocol", ErrInvalidSpec)
		}
		if err := validateOAuthOrOIDC(s.OIDC.GrantTypes, s.OIDC.RedirectURIs); err != nil {
			return err
		}
		for _, u := range s.OIDC.PostLogoutURIs {
			if err := validateHTTPURL("postLogoutURI", u); err != nil {
				return err
			}
		}
		return nil
	case ProtocolSAML:
		if s.SAML == nil {
			return fmt.Errorf("%w: saml config is required when protocol is saml", ErrInvalidSpec)
		}
		if s.OAuth2 != nil || s.OIDC != nil {
			return fmt.Errorf("%w: only saml config may be set for saml protocol", ErrInvalidSpec)
		}
		if strings.TrimSpace(s.SAML.EntityID) == "" {
			return fmt.Errorf("%w: saml.entityID is required", ErrInvalidSpec)
		}
		if err := validateHTTPURL("saml.acsURL", s.SAML.ACSURL); err != nil {
			return err
		}
		if s.SAML.SLOURL != "" {
			if err := validateHTTPURL("saml.sloURL", s.SAML.SLOURL); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("%w: unsupported protocol %q (must be oauth2, oidc, or saml)", ErrInvalidSpec, s.Protocol)
	}
}

func validateOAuthOrOIDC(grantTypes, redirectURIs []string) error {
	needsRedirect := len(grantTypes) == 0
	for _, g := range grantTypes {
		if g == "authorization_code" || g == "implicit" {
			needsRedirect = true
		}
	}
	if needsRedirect && len(redirectURIs) == 0 {
		return fmt.Errorf("%w: redirectURIs must not be empty for interactive grant types", ErrInvalidSpec)
	}
	for _, u := range redirectURIs {
		if err := validateHTTPURL("redirectURI", u); err != nil {
			return err
		}
	}
	return nil
}

func validateHTTPURL(field, raw string) error {
	if strings.TrimSpace(raw) == "" {
		return fmt.Errorf("%w: %s cannot be empty", ErrInvalidSpec, field)
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%w: %s %q must be a valid http or https URL", ErrInvalidSpec, field, raw)
	}
	return nil
}
