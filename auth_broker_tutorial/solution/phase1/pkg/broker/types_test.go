package broker

import (
	"errors"
	"testing"
)

func TestClientSpecValidate(t *testing.T) {
	tests := []struct {
		name    string
		spec    ClientSpec
		wantErr bool
	}{
		{
			name: "valid oauth2 client_credentials without redirects",
			spec: ClientSpec{
				Name:     "svc-worker",
				Protocol: ProtocolOAuth2,
				OAuth2: &OAuth2Config{
					GrantTypes: []string{"client_credentials"},
					Scopes:     []string{"read:orders"},
				},
			},
			wantErr: false,
		},
		{
			name: "valid oidc authorization_code",
			spec: ClientSpec{
				Name:     "web-app",
				Protocol: ProtocolOIDC,
				OIDC: &OIDCConfig{
					RedirectURIs: []string{"http://localhost:3000/callback"},
					GrantTypes:   []string{"authorization_code"},
					Scopes:       []string{"openid", "profile", "email"},
				},
			},
			wantErr: false,
		},
		{
			name: "valid saml sp",
			spec: ClientSpec{
				Name:     "saml-app",
				Protocol: ProtocolSAML,
				SAML: &SAMLConfig{
					EntityID: "urn:example:saml-app",
					ACSURL:   "https://app.example.com/saml/acs",
					SLOURL:   "https://app.example.com/saml/slo",
				},
			},
			wantErr: false,
		},
		{
			name: "missing name",
			spec: ClientSpec{
				Protocol: ProtocolOAuth2,
				OAuth2:   &OAuth2Config{GrantTypes: []string{"client_credentials"}},
			},
			wantErr: true,
		},
		{
			name: "mismatched config block",
			spec: ClientSpec{
				Name:     "bad-mix",
				Protocol: ProtocolOIDC,
				OAuth2:   &OAuth2Config{GrantTypes: []string{"client_credentials"}},
			},
			wantErr: true,
		},
		{
			name: "oidc missing redirect for auth code",
			spec: ClientSpec{
				Name:     "no-redirect",
				Protocol: ProtocolOIDC,
				OIDC:     &OIDCConfig{GrantTypes: []string{"authorization_code"}},
			},
			wantErr: true,
		},
		{
			name: "saml invalid acs url",
			spec: ClientSpec{
				Name:     "bad-saml",
				Protocol: ProtocolSAML,
				SAML: &SAMLConfig{
					EntityID: "urn:example:bad",
					ACSURL:   "not-a-url",
				},
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.spec.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected validation error, got nil")
			}
			if tc.wantErr && !errors.Is(err, ErrInvalidSpec) {
				t.Fatalf("expected ErrInvalidSpec, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
