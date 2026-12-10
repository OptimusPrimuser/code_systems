package inmemory

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider"
)

// Provider is a thread-safe in-memory implementation of provider.Provider for unit and envtest suites.
type Provider struct {
	mu      sync.RWMutex
	clients map[string]broker.ClientRecord
	nextSeq int
}

// New returns a fresh in-memory Provider supporting OAuth2, OIDC, and SAML.
func New() *Provider {
	return &Provider{
		clients: make(map[string]broker.ClientRecord),
	}
}

// Name returns the driver identifier.
func (p *Provider) Name() string {
	return "inmemory"
}

// Capabilities reports all three protocols as supported.
func (p *Provider) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Protocols: []broker.Protocol{broker.ProtocolOAuth2, broker.ProtocolOIDC, broker.ProtocolSAML},
	}
}

// Ping always succeeds for the in-memory provider.
func (p *Provider) Ping(context.Context) error {
	return nil
}

// CreateClient stores a new client record and generates deterministic credentials/metadata.
func (p *Provider) CreateClient(_ context.Context, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	for _, existing := range p.clients {
		if existing.Spec.Name == spec.Name {
			return nil, fmt.Errorf("%w: client %q", broker.ErrAlreadyExists, spec.Name)
		}
	}

	p.nextSeq++
	id := spec.Name
	if spec.Protocol == broker.ProtocolSAML && spec.SAML != nil {
		id = spec.SAML.EntityID
	}

	creds := buildMockCredentials(spec, id, p.nextSeq)
	rec := broker.ClientRecord{
		ID:          id,
		ProviderID:  fmt.Sprintf("mem-%d", p.nextSeq),
		Spec:        cloneSpec(spec),
		Credentials: creds,
	}
	p.clients[id] = rec
	cp := cloneRecord(rec)
	return &cp, nil
}

// GetClient retrieves a stored client by ID.
func (p *Provider) GetClient(_ context.Context, id string) (*broker.ClientRecord, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	rec, ok := p.clients[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", broker.ErrNotFound, id)
	}
	cp := cloneRecord(rec)
	return &cp, nil
}

// UpdateClient replaces the spec of an existing client while preserving its ID and generated secret.
func (p *Provider) UpdateClient(_ context.Context, id string, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	rec, ok := p.clients[id]
	if !ok {
		return nil, fmt.Errorf("%w: %s", broker.ErrNotFound, id)
	}
	if rec.Spec.Protocol != spec.Protocol {
		return nil, fmt.Errorf("%w: cannot change protocol from %s to %s", broker.ErrInvalidSpec, rec.Spec.Protocol, spec.Protocol)
	}
	rec.Spec = cloneSpec(spec)
	p.clients[id] = rec
	cp := cloneRecord(rec)
	return &cp, nil
}

// DeleteClient removes a client by ID.
func (p *Provider) DeleteClient(_ context.Context, id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, ok := p.clients[id]; !ok {
		return fmt.Errorf("%w: %s", broker.ErrNotFound, id)
	}
	delete(p.clients, id)
	return nil
}

// ListClients returns all stored clients sorted by ID.
func (p *Provider) ListClients(_ context.Context) ([]broker.ClientRecord, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	out := make([]broker.ClientRecord, 0, len(p.clients))
	for _, rec := range p.clients {
		out = append(out, cloneRecord(rec))
	}
	slices.SortFunc(out, func(a, b broker.ClientRecord) int {
		return strings.Compare(a.ID, b.ID)
	})
	return out, nil
}

func buildMockCredentials(spec broker.ClientSpec, id string, seq int) broker.ClientCredentials {
	switch spec.Protocol {
	case broker.ProtocolOAuth2:
		creds := broker.ClientCredentials{
			ClientID:      id,
			IssuerURL:     "http://inmemory.local/realms/demo",
			TokenEndpoint: "http://inmemory.local/realms/demo/protocol/openid-connect/token",
		}
		if !spec.OAuth2.PublicClient {
			creds.ClientSecret = fmt.Sprintf("mem-secret-%d", seq)
		}
		return creds
	case broker.ProtocolOIDC:
		creds := broker.ClientCredentials{
			ClientID:          id,
			IssuerURL:         "http://inmemory.local/realms/demo",
			TokenEndpoint:     "http://inmemory.local/realms/demo/protocol/openid-connect/token",
			AuthorizeEndpoint: "http://inmemory.local/realms/demo/protocol/openid-connect/auth",
			JWKSURI:           "http://inmemory.local/realms/demo/protocol/openid-connect/certs",
		}
		if !spec.OIDC.PublicClient {
			creds.ClientSecret = fmt.Sprintf("mem-secret-%d", seq)
		}
		return creds
	case broker.ProtocolSAML:
		return broker.ClientCredentials{
			ClientID:          id,
			IdPEntityID:       "http://inmemory.local/realms/demo",
			SSOURL:            "http://inmemory.local/realms/demo/protocol/saml",
			SLOURL:            "http://inmemory.local/realms/demo/protocol/saml",
			IdPCertificatePEM: "-----BEGIN CERTIFICATE-----\nINMEMORYMOCKCERT\n-----END CERTIFICATE-----\n",
			IdPMetadataXML:    `<EntityDescriptor entityID="http://inmemory.local/realms/demo"><IDPSSODescriptor/></EntityDescriptor>`,
		}
	default:
		return broker.ClientCredentials{ClientID: id}
	}
}

func cloneRecord(r broker.ClientRecord) broker.ClientRecord {
	r.Spec = cloneSpec(r.Spec)
	return r
}

func cloneSpec(s broker.ClientSpec) broker.ClientSpec {
	if s.OAuth2 != nil {
		cp := *s.OAuth2
		cp.RedirectURIs = slices.Clone(s.OAuth2.RedirectURIs)
		cp.GrantTypes = slices.Clone(s.OAuth2.GrantTypes)
		cp.Scopes = slices.Clone(s.OAuth2.Scopes)
		s.OAuth2 = &cp
	}
	if s.OIDC != nil {
		cp := *s.OIDC
		cp.RedirectURIs = slices.Clone(s.OIDC.RedirectURIs)
		cp.PostLogoutURIs = slices.Clone(s.OIDC.PostLogoutURIs)
		cp.GrantTypes = slices.Clone(s.OIDC.GrantTypes)
		cp.Scopes = slices.Clone(s.OIDC.Scopes)
		s.OIDC = &cp
	}
	if s.SAML != nil {
		cp := *s.SAML
		s.SAML = &cp
	}
	return s
}
