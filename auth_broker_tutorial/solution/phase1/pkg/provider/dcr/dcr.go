package dcr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider"
)

// DiscoveryDocument holds standard OIDC/OAuth2 metadata endpoints.
type DiscoveryDocument struct {
	Issuer                string `json:"issuer"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	RegistrationEndpoint  string `json:"registration_endpoint"`
	JWKSURI               string `json:"jwks_uri"`
}

// Config configures a generic RFC 7591/7592 Dynamic Client Registration provider.
type Config struct {
	IssuerURL          string
	InitialAccessToken string
	HTTPClient         *http.Client
}

type clientSession struct {
	RegistrationURI string
	AccessToken     string
	Protocol        broker.Protocol
}

// Provider implements provider.Provider using OIDC Discovery + RFC 7591/7592.
type Provider struct {
	issuerURL  string
	iat        string
	httpClient *http.Client

	mu        sync.RWMutex
	discovery *DiscoveryDocument
	sessions  map[string]clientSession
}

type dcrPayload struct {
	ClientID                string   `json:"client_id,omitempty"`
	ClientSecret            string   `json:"client_secret,omitempty"`
	ClientName              string   `json:"client_name,omitempty"`
	RedirectURIs            []string `json:"redirect_uris,omitempty"`
	PostLogoutRedirectURIs  []string `json:"post_logout_redirect_uris,omitempty"`
	GrantTypes              []string `json:"grant_types,omitempty"`
	ResponseTypes           []string `json:"response_types,omitempty"`
	Scope                   string   `json:"scope,omitempty"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method,omitempty"`
	IDTokenSignedRespAlg    string   `json:"id_token_signed_response_alg,omitempty"`
	RegistrationAccessToken string   `json:"registration_access_token,omitempty"`
	RegistrationClientURI   string   `json:"registration_client_uri,omitempty"`
}

// New creates a DCR provider targeting the given OIDC/OAuth2 issuer URL.
func New(cfg Config) (*Provider, error) {
	issuer := strings.TrimRight(strings.TrimSpace(cfg.IssuerURL), "/")
	if issuer == "" {
		return nil, fmt.Errorf("%w: issuerURL is required for dcr provider", broker.ErrInvalidSpec)
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &Provider{
		issuerURL:  issuer,
		iat:        strings.TrimSpace(cfg.InitialAccessToken),
		httpClient: client,
		sessions:   make(map[string]clientSession),
	}, nil
}

// NewFromMap constructs a DCR provider from a generic string config map.
func NewFromMap(cfg map[string]string) (provider.Provider, error) {
	return New(Config{
		IssuerURL:          cfg["issuerURL"],
		InitialAccessToken: cfg["initialAccessToken"],
	})
}

// Name returns the driver identifier.
func (p *Provider) Name() string {
	return "dcr"
}

// Capabilities reports OAuth2 and OIDC as supported (SAML has no DCR standard).
func (p *Provider) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Protocols: []broker.Protocol{broker.ProtocolOAuth2, broker.ProtocolOIDC},
	}
}

// SetClientToken restores a previously saved RFC 7592 Registration Access Token and URI.
func (p *Provider) SetClientToken(clientID, token, regURI string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	sess := p.sessions[clientID]
	sess.AccessToken = token
	if regURI != "" {
		sess.RegistrationURI = regURI
	}
	p.sessions[clientID] = sess
}

// ClientToken returns the current RFC 7592 Registration Access Token and URI for a client.
func (p *Provider) ClientToken(clientID string) (token string, regURI string, ok bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	sess, exists := p.sessions[clientID]
	return sess.AccessToken, sess.RegistrationURI, exists
}

// Discover fetches and caches the IdP's discovery document.
func (p *Provider) Discover(ctx context.Context) (*DiscoveryDocument, error) {
	p.mu.RLock()
	cached := p.discovery
	p.mu.RUnlock()
	if cached != nil {
		return cached, nil
	}

	endpoints := []string{
		p.issuerURL + "/.well-known/openid-configuration",
		p.issuerURL + "/.well-known/oauth-authorization-server",
	}

	var lastErr error
	for _, ep := range endpoints {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep, nil)
		if err != nil {
			return nil, err
		}
		resp, err := p.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			lastErr = fmt.Errorf("discovery endpoint %s returned 404", ep)
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("discovery endpoint %s returned HTTP %d: %s", ep, resp.StatusCode, strings.TrimSpace(string(body)))
		}
		var doc DiscoveryDocument
		if err := json.Unmarshal(body, &doc); err != nil {
			return nil, fmt.Errorf("parse discovery document from %s: %w", ep, err)
		}
		if doc.RegistrationEndpoint == "" {
			return nil, fmt.Errorf("discovery document at %s is missing registration_endpoint", ep)
		}
		p.mu.Lock()
		p.discovery = &doc
		p.mu.Unlock()
		return &doc, nil
	}
	return nil, fmt.Errorf("oidc/oauth discovery failed: %w", lastErr)
}

// Ping verifies OIDC/OAuth2 discovery works and exposes a registration endpoint.
func (p *Provider) Ping(ctx context.Context) error {
	_, err := p.Discover(ctx)
	return err
}

// CreateClient registers a new OAuth2 or OIDC client via RFC 7591 POST.
func (p *Provider) CreateClient(ctx context.Context, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if !p.Capabilities().Supports(spec.Protocol) {
		return nil, fmt.Errorf("%w: %s is not supported by dcr", broker.ErrUnsupportedProtocol, spec.Protocol)
	}

	doc, err := p.Discover(ctx)
	if err != nil {
		return nil, err
	}

	payload := specToDCRPayload("", spec)
	out, err := p.doDCR(ctx, http.MethodPost, doc.RegistrationEndpoint, p.iat, payload)
	if err != nil {
		return nil, err
	}

	p.saveSession(out.ClientID, out.RegistrationClientURI, out.RegistrationAccessToken, spec.Protocol)
	return dcrToRecord(out, spec.Protocol, doc), nil
}

// GetClient reads a client registration via RFC 7592 GET.
func (p *Provider) GetClient(ctx context.Context, id string) (*broker.ClientRecord, error) {
	doc, err := p.Discover(ctx)
	if err != nil {
		return nil, err
	}
	uri, tok, proto, ok := p.resolveSession(doc, id)
	if !ok {
		return nil, fmt.Errorf("%w: %s (no registration token recorded)", broker.ErrNotFound, id)
	}

	out, err := p.doDCR(ctx, http.MethodGet, uri, tok, nil)
	if err != nil {
		return nil, err
	}
	if proto == "" {
		proto = inferProtocol(out)
	}
	p.saveSession(out.ClientID, out.RegistrationClientURI, out.RegistrationAccessToken, proto)
	return dcrToRecord(out, proto, doc), nil
}

// UpdateClient updates an existing client registration via RFC 7592 PUT.
func (p *Provider) UpdateClient(ctx context.Context, id string, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if !p.Capabilities().Supports(spec.Protocol) {
		return nil, fmt.Errorf("%w: %s is not supported by dcr", broker.ErrUnsupportedProtocol, spec.Protocol)
	}
	doc, err := p.Discover(ctx)
	if err != nil {
		return nil, err
	}
	uri, tok, _, ok := p.resolveSession(doc, id)
	if !ok {
		return nil, fmt.Errorf("%w: %s (no registration token recorded)", broker.ErrNotFound, id)
	}

	payload := specToDCRPayload(id, spec)
	out, err := p.doDCR(ctx, http.MethodPut, uri, tok, payload)
	if err != nil {
		return nil, err
	}
	p.saveSession(out.ClientID, out.RegistrationClientURI, out.RegistrationAccessToken, spec.Protocol)
	return dcrToRecord(out, spec.Protocol, doc), nil
}

// DeleteClient deletes a client registration via RFC 7592 DELETE.
func (p *Provider) DeleteClient(ctx context.Context, id string) error {
	doc, err := p.Discover(ctx)
	if err != nil {
		return err
	}
	uri, tok, _, ok := p.resolveSession(doc, id)
	if !ok {
		return fmt.Errorf("%w: %s", broker.ErrNotFound, id)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, uri, nil)
	if err != nil {
		return err
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return err
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusUnauthorized {
		if resp.StatusCode == http.StatusNotFound {
			return fmt.Errorf("%w: %s", broker.ErrNotFound, id)
		}
		return fmt.Errorf("dcr DELETE %s returned HTTP %d: %s", uri, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("dcr DELETE %s returned HTTP %d: %s", uri, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	p.mu.Lock()
	delete(p.sessions, id)
	p.mu.Unlock()
	return nil
}

// ListClients fetches current records for all clients tracked by this DCR session map.
func (p *Provider) ListClients(ctx context.Context) ([]broker.ClientRecord, error) {
	p.mu.RLock()
	ids := make([]string, 0, len(p.sessions))
	for id := range p.sessions {
		ids = append(ids, id)
	}
	p.mu.RUnlock()
	slices.Sort(ids)

	out := make([]broker.ClientRecord, 0, len(ids))
	for _, id := range ids {
		rec, err := p.GetClient(ctx, id)
		if err != nil {
			continue
		}
		out = append(out, *rec)
	}
	return out, nil
}

func (p *Provider) resolveSession(doc *DiscoveryDocument, id string) (uri, token string, proto broker.Protocol, ok bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	sess, exists := p.sessions[id]
	if !exists || sess.AccessToken == "" {
		return "", "", "", false
	}
	uri = sess.RegistrationURI
	if uri == "" {
		uri = strings.TrimRight(doc.RegistrationEndpoint, "/") + "/" + id
	}
	return uri, sess.AccessToken, sess.Protocol, true
}

func (p *Provider) saveSession(clientID, regURI, regToken string, proto broker.Protocol) {
	if clientID == "" {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	sess := p.sessions[clientID]
	if regURI != "" {
		sess.RegistrationURI = regURI
	}
	if regToken != "" {
		sess.AccessToken = regToken
	}
	if proto != "" {
		sess.Protocol = proto
	}
	p.sessions[clientID] = sess
}

func (p *Provider) doDCR(ctx context.Context, method, targetURL, bearer string, payload *dcrPayload) (*dcrPayload, error) {
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
	if err != nil {
		return nil, err
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	rawResp, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w: %s", broker.ErrNotFound, targetURL)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("dcr %s %s returned HTTP %d: %s", method, targetURL, resp.StatusCode, strings.TrimSpace(string(rawResp)))
	}

	var out dcrPayload
	if err := json.Unmarshal(rawResp, &out); err != nil {
		return nil, fmt.Errorf("decode dcr response: %w", err)
	}
	return &out, nil
}

func specToDCRPayload(clientID string, spec broker.ClientSpec) *dcrPayload {
	p := &dcrPayload{
		ClientID:   clientID,
		ClientName: spec.Name,
	}

	var grants, redirects, scopes []string
	var publicClient bool

	switch spec.Protocol {
	case broker.ProtocolOAuth2:
		grants = slices.Clone(spec.OAuth2.GrantTypes)
		redirects = slices.Clone(spec.OAuth2.RedirectURIs)
		scopes = slices.Clone(spec.OAuth2.Scopes)
		publicClient = spec.OAuth2.PublicClient
	case broker.ProtocolOIDC:
		grants = slices.Clone(spec.OIDC.GrantTypes)
		redirects = slices.Clone(spec.OIDC.RedirectURIs)
		scopes = slices.Clone(spec.OIDC.Scopes)
		publicClient = spec.OIDC.PublicClient
		p.PostLogoutRedirectURIs = slices.Clone(spec.OIDC.PostLogoutURIs)
		p.IDTokenSignedRespAlg = spec.OIDC.IDTokenSignedRespAlg
		if !slices.Contains(scopes, "openid") {
			scopes = append([]string{"openid"}, scopes...)
		}
	}

	if len(grants) == 0 {
		grants = []string{"authorization_code"}
	}
	p.GrantTypes = grants
	p.RedirectURIs = redirects
	if slices.Contains(grants, "authorization_code") {
		p.ResponseTypes = []string{"code"}
	} else {
		p.ResponseTypes = []string{}
	}
	if len(scopes) > 0 {
		p.Scope = strings.Join(scopes, " ")
	}
	if publicClient {
		p.TokenEndpointAuthMethod = "none"
	} else {
		p.TokenEndpointAuthMethod = "client_secret_basic"
	}
	return p
}

func inferProtocol(p *dcrPayload) broker.Protocol {
	for _, s := range strings.Fields(p.Scope) {
		if s == "openid" {
			return broker.ProtocolOIDC
		}
	}
	return broker.ProtocolOAuth2
}

func dcrToRecord(out *dcrPayload, proto broker.Protocol, doc *DiscoveryDocument) *broker.ClientRecord {
	scopes := strings.Fields(out.Scope)
	publicClient := out.TokenEndpointAuthMethod == "none"

	spec := broker.ClientSpec{
		Name:     out.ClientName,
		Protocol: proto,
	}
	if spec.Name == "" {
		spec.Name = out.ClientID
	}

	if proto == broker.ProtocolOIDC {
		spec.OIDC = &broker.OIDCConfig{
			RedirectURIs:         out.RedirectURIs,
			PostLogoutURIs:       out.PostLogoutRedirectURIs,
			GrantTypes:           out.GrantTypes,
			Scopes:               scopes,
			PublicClient:         publicClient,
			IDTokenSignedRespAlg: out.IDTokenSignedRespAlg,
		}
	} else {
		spec.OAuth2 = &broker.OAuth2Config{
			RedirectURIs: out.RedirectURIs,
			GrantTypes:   out.GrantTypes,
			Scopes:       scopes,
			PublicClient: publicClient,
		}
	}

	return &broker.ClientRecord{
		ID:         out.ClientID,
		ProviderID: out.ClientID,
		Spec:       spec,
		Credentials: broker.ClientCredentials{
			ClientID:          out.ClientID,
			ClientSecret:      out.ClientSecret,
			IssuerURL:         doc.Issuer,
			TokenEndpoint:     doc.TokenEndpoint,
			AuthorizeEndpoint: doc.AuthorizationEndpoint,
			JWKSURI:           doc.JWKSURI,
			RegistrationURI:   out.RegistrationClientURI,
			RegistrationToken: out.RegistrationAccessToken,
		},
	}
}
