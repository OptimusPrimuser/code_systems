package providertest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider"
)

// RunConformance exercises CRUD, error semantics, and updates for every protocol
// advertised by p.Capabilities().
func RunConformance(t *testing.T, p provider.Provider) {
	t.Helper()
	ctx := context.Background()

	if err := p.Ping(ctx); err != nil {
		t.Fatalf("Ping() failed: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	caps := p.Capabilities()

	if caps.Supports(broker.ProtocolOAuth2) {
		t.Run("oauth2_crud", func(t *testing.T) {
			spec := broker.ClientSpec{
				Name:        "conf-oauth2-" + suffix,
				Description: "conformance oauth2",
				Protocol:    broker.ProtocolOAuth2,
				OAuth2: &broker.OAuth2Config{
					GrantTypes: []string{"client_credentials"},
					Scopes:     []string{"profile"},
				},
			}
			rec, err := p.CreateClient(ctx, spec)
			if err != nil {
				t.Fatalf("CreateClient(oauth2) failed: %v", err)
			}
			t.Cleanup(func() { _ = p.DeleteClient(ctx, rec.ID) })

			if rec.Credentials.ClientID == "" {
				t.Fatalf("expected non-empty ClientID")
			}

			got, err := p.GetClient(ctx, rec.ID)
			if err != nil {
				t.Fatalf("GetClient(oauth2) failed: %v", err)
			}
			if got.ID != rec.ID {
				t.Fatalf("GetClient ID mismatch: got %q want %q", got.ID, rec.ID)
			}

			spec.Name = "conf-oauth2-updated-" + suffix
			updated, err := p.UpdateClient(ctx, rec.ID, spec)
			if err != nil {
				t.Fatalf("UpdateClient(oauth2) failed: %v", err)
			}
			if updated.Spec.Name != spec.Name {
				t.Fatalf("expected updated name %q, got %q", spec.Name, updated.Spec.Name)
			}

			if err := p.DeleteClient(ctx, rec.ID); err != nil {
				t.Fatalf("DeleteClient(oauth2) failed: %v", err)
			}
			if _, err := p.GetClient(ctx, rec.ID); !errors.Is(err, broker.ErrNotFound) {
				t.Fatalf("expected ErrNotFound after delete, got %v", err)
			}
		})
	}

	if caps.Supports(broker.ProtocolOIDC) {
		t.Run("oidc_crud", func(t *testing.T) {
			spec := broker.ClientSpec{
				Name:        "conf-oidc-" + suffix,
				Description: "conformance oidc",
				Protocol:    broker.ProtocolOIDC,
				OIDC: &broker.OIDCConfig{
					RedirectURIs: []string{"http://localhost:3000/callback"},
					GrantTypes:   []string{"authorization_code"},
					Scopes:       []string{"openid", "email"},
				},
			}
			rec, err := p.CreateClient(ctx, spec)
			if err != nil {
				t.Fatalf("CreateClient(oidc) failed: %v", err)
			}
			t.Cleanup(func() { _ = p.DeleteClient(ctx, rec.ID) })

			spec.OIDC.RedirectURIs = []string{"http://localhost:3000/v2/callback"}
			updated, err := p.UpdateClient(ctx, rec.ID, spec)
			if err != nil {
				t.Fatalf("UpdateClient(oidc) failed: %v", err)
			}
			if !slices.Contains(updated.Spec.OIDC.RedirectURIs, "http://localhost:3000/v2/callback") {
				t.Fatalf("expected updated redirect URI, got %v", updated.Spec.OIDC.RedirectURIs)
			}

			if err := p.DeleteClient(ctx, rec.ID); err != nil {
				t.Fatalf("DeleteClient(oidc) failed: %v", err)
			}
			if _, err := p.GetClient(ctx, rec.ID); !errors.Is(err, broker.ErrNotFound) {
				t.Fatalf("expected ErrNotFound after delete, got %v", err)
			}
		})
	}

	if caps.Supports(broker.ProtocolSAML) {
		t.Run("saml_crud", func(t *testing.T) {
			spec := broker.ClientSpec{
				Name:        "conf-saml-" + suffix,
				Description: "conformance saml",
				Protocol:    broker.ProtocolSAML,
				SAML: &broker.SAMLConfig{
					EntityID: "urn:example:conf-" + suffix,
					ACSURL:   "https://app.example.com/saml/acs",
					SLOURL:   "https://app.example.com/saml/slo",
				},
			}
			rec, err := p.CreateClient(ctx, spec)
			if err != nil {
				t.Fatalf("CreateClient(saml) failed: %v", err)
			}
			t.Cleanup(func() { _ = p.DeleteClient(ctx, rec.ID) })

			if rec.Credentials.IdPMetadataXML == "" || rec.Credentials.SSOURL == "" {
				t.Fatalf("expected IdP metadata XML and SSO URL, got %+v", rec.Credentials)
			}

			spec.SAML.ACSURL = "https://app.example.com/saml/v2/acs"
			updated, err := p.UpdateClient(ctx, rec.ID, spec)
			if err != nil {
				t.Fatalf("UpdateClient(saml) failed: %v", err)
			}
			if updated.Spec.SAML.ACSURL != "https://app.example.com/saml/v2/acs" {
				t.Fatalf("expected updated ACS URL, got %q", updated.Spec.SAML.ACSURL)
			}

			if err := p.DeleteClient(ctx, rec.ID); err != nil {
				t.Fatalf("DeleteClient(saml) failed: %v", err)
			}
			if _, err := p.GetClient(ctx, rec.ID); !errors.Is(err, broker.ErrNotFound) {
				t.Fatalf("expected ErrNotFound after delete, got %v", err)
			}
		})
	}

	t.Run("not_found_errors", func(t *testing.T) {
		missingID := "does-not-exist-" + suffix
		if _, err := p.GetClient(ctx, missingID); !errors.Is(err, broker.ErrNotFound) {
			t.Fatalf("GetClient missing expected ErrNotFound, got %v", err)
		}
		if err := p.DeleteClient(ctx, missingID); !errors.Is(err, broker.ErrNotFound) {
			t.Fatalf("DeleteClient missing expected ErrNotFound, got %v", err)
		}
	})
}
