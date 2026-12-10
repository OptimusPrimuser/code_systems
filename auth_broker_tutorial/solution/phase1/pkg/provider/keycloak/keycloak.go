package keycloak

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider"
	"example.com/auth-broker/pkg/samlmeta"
)

// Config configures the Keycloak Admin REST + SAML 2.0 provider.
type Config struct {
	BaseURL    string
	Realm      string
	AdminRealm string
	ClientID   string
	Username   string
	Password   string
	HTTPClient *http.Client
}

// Provider implements provider.Provider against Keycloak for OAuth2, OIDC, and SAML 2.0.
type Provider struct {
	baseURL    string
	realm      string
	adminRealm string
	clientID   string
	username   string
	password   string
	httpClient *http.Client

	mu          sync.Mutex
	accessToken string
	tokenExpiry time.Time
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

type kcClient struct {
	ID                        string            `json:"id,omitempty"`
	ClientID                  string            `json:"clientId"`
	Name                      string            `json:"name,omitempty"`
	Description               string            `json:"description,omitempty"`
	Enabled                   bool              `json:"enabled"`
	Protocol                  string            `json:"protocol"`
	PublicClient              bool              `json:"publicClient"`
	StandardFlowEnabled       bool              `json:"standardFlowEnabled"`
	ImplicitFlowEnabled       bool              `json:"implicitFlowEnabled"`
	DirectAccessGrantsEnabled bool              `json:"directAccessGrantsEnabled"`
	ServiceAccountsEnabled    bool              `json:"serviceAccountsEnabled"`
	BaseURL                   string            `json:"baseUrl,omitempty"`
	RedirectURIs              []string          `json:"redirectUris,omitempty"`
	Attributes                map[string]string `json:"attributes,omitempty"`
}

type kcSecretResponse struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// New constructs a Keycloak Admin REST provider.
func New(cfg Config) (*Provider, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("%w: baseURL is required for keycloak provider", broker.ErrInvalidSpec)
	}
	realm := strings.TrimSpace(cfg.Realm)
	if realm == "" {
		return nil, fmt.Errorf("%w: realm is required for keycloak provider", broker.ErrInvalidSpec)
	}
	adminRealm := strings.TrimSpace(cfg.AdminRealm)
	if adminRealm == "" {
		adminRealm = "master"
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	if clientID == "" {
		clientID = "admin-cli"
	}
	if cfg.Username == "" || cfg.Password == "" {
		return nil, fmt.Errorf("%w: username and password are required for keycloak provider", broker.ErrInvalidSpec)
	}
	hc := cfg.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 15 * time.Second}
	}
	return &Provider{
		baseURL:    base,
		realm:      realm,
		adminRealm: adminRealm,
		clientID:   clientID,
		username:   cfg.Username,
		password:   cfg.Password,
		httpClient: hc,
	}, nil
}

// NewFromMap constructs a Keycloak provider from a generic string config map.
func NewFromMap(cfg map[string]string) (provider.Provider, error) {
	return New(Config{
		BaseURL:  cfg["baseURL"],
		Realm:    cfg["realm"],
		Username: cfg["username"],
		Password: cfg["password"],
	})
}

// Name returns the driver identifier.
func (p *Provider) Name() string {
	return "keycloak"
}

// Capabilities reports OAuth2, OIDC, and SAML as supported.
func (p *Provider) Capabilities() provider.Capabilities {
	return provider.Capabilities{
		Protocols: []broker.Protocol{broker.ProtocolOAuth2, broker.ProtocolOIDC, broker.ProtocolSAML},
	}
}

// Ping verifies admin authentication and target realm reachability.
func (p *Provider) Ping(ctx context.Context) error {
	if _, err := p.getToken(ctx); err != nil {
		return err
	}
	_, status, err := p.doJSON(ctx, http.MethodGet, fmt.Sprintf("%s/admin/realms/%s", p.baseURL, url.PathEscape(p.realm)), nil)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("keycloak realm %q check returned HTTP %d", p.realm, status)
	}
	return nil
}

// CreateClient registers an OAuth2, OIDC, or SAML client in Keycloak.
func (p *Provider) CreateClient(ctx context.Context, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	rep, err := p.specToKCClient(ctx, spec)
	if err != nil {
		return nil, err
	}

	raw, status, err := p.doJSON(ctx, http.MethodPost, p.clientsURL(), rep)
	if err != nil {
		return nil, err
	}
	if status == http.StatusConflict {
		return nil, fmt.Errorf("%w: %s", broker.ErrAlreadyExists, rep.ClientID)
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("keycloak create client returned HTTP %d: %s", status, strings.TrimSpace(string(raw)))
	}

	return p.GetClient(ctx, rep.ClientID)
}

// GetClient looks up a client by its protocol ClientID and loads credentials/metadata.
func (p *Provider) GetClient(ctx context.Context, id string) (*broker.ClientRecord, error) {
	kc, err := p.findByClientID(ctx, id)
	if err != nil {
		return nil, err
	}
	return p.toClientRecord(ctx, kc)
}

// UpdateClient updates an existing client in Keycloak while preserving its internal UUID and secret.
func (p *Provider) UpdateClient(ctx context.Context, id string, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	existing, err := p.findByClientID(ctx, id)
	if err != nil {
		return nil, err
	}
	rep, err := p.specToKCClient(ctx, spec)
	if err != nil {
		return nil, err
	}
	rep.ID = existing.ID
	rep.ClientID = existing.ClientID

	raw, status, err := p.doJSON(ctx, http.MethodPut, fmt.Sprintf("%s/%s", p.clientsURL(), url.PathEscape(existing.ID)), rep)
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotFound {
		return nil, fmt.Errorf("%w: %s", broker.ErrNotFound, id)
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("keycloak update client returned HTTP %d: %s", status, strings.TrimSpace(string(raw)))
	}
	return p.GetClient(ctx, existing.ClientID)
}

// DeleteClient removes a client from Keycloak by its protocol ClientID.
func (p *Provider) DeleteClient(ctx context.Context, id string) error {
	existing, err := p.findByClientID(ctx, id)
	if err != nil {
		return err
	}
	raw, status, err := p.doJSON(ctx, http.MethodDelete, fmt.Sprintf("%s/%s", p.clientsURL(), url.PathEscape(existing.ID)), nil)
	if err != nil {
		return err
	}
	if status == http.StatusNotFound {
		return fmt.Errorf("%w: %s", broker.ErrNotFound, id)
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("keycloak delete client returned HTTP %d: %s", status, strings.TrimSpace(string(raw)))
	}
	return nil
}

// ListClients returns all clients in the realm tagged as managed by auth-broker.
func (p *Provider) ListClients(ctx context.Context) ([]broker.ClientRecord, error) {
	raw, status, err := p.doJSON(ctx, http.MethodGet, p.clientsURL(), nil)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("keycloak list clients returned HTTP %d: %s", status, strings.TrimSpace(string(raw)))
	}
	var all []kcClient
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, fmt.Errorf("decode keycloak clients: %w", err)
	}

	out := make([]broker.ClientRecord, 0, len(all))
	for i := range all {
		if all[i].Attributes["managed-by"] != "auth-broker" {
			continue
		}
		rec, err := p.toClientRecord(ctx, &all[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, nil
}

func (p *Provider) clientsURL() string {
	return fmt.Sprintf("%s/admin/realms/%s/clients", p.baseURL, url.PathEscape(p.realm))
}

func (p *Provider) findByClientID(ctx context.Context, clientID string) (*kcClient, error) {
	u := fmt.Sprintf("%s?clientId=%s", p.clientsURL(), url.QueryEscape(clientID))
	raw, status, err := p.doJSON(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("keycloak query client %q returned HTTP %d: %s", clientID, status, strings.TrimSpace(string(raw)))
	}
	var matches []kcClient
	if err := json.Unmarshal(raw, &matches); err != nil {
		return nil, fmt.Errorf("decode keycloak client query: %w", err)
	}
	for i := range matches {
		if matches[i].ClientID == clientID {
			return &matches[i], nil
		}
	}
	return nil, fmt.Errorf("%w: %s", broker.ErrNotFound, clientID)
}

func (p *Provider) specToKCClient(ctx context.Context, spec broker.ClientSpec) (*kcClient, error) {
	attrs := map[string]string{
		"managed-by":      "auth-broker",
		"broker.protocol": string(spec.Protocol),
	}

	switch spec.Protocol {
	case broker.ProtocolOAuth2, broker.ProtocolOIDC:
		var grants, redirects, scopes []string
		var publicClient bool
		if spec.Protocol == broker.ProtocolOAuth2 {
			grants = spec.OAuth2.GrantTypes
			redirects = spec.OAuth2.RedirectURIs
			scopes = spec.OAuth2.Scopes
			publicClient = spec.OAuth2.PublicClient
		} else {
			grants = spec.OIDC.GrantTypes
			redirects = spec.OIDC.RedirectURIs
			scopes = spec.OIDC.Scopes
			publicClient = spec.OIDC.PublicClient
			if len(spec.OIDC.PostLogoutURIs) > 0 {
				attrs["post.logout.redirect.uris"] = strings.Join(spec.OIDC.PostLogoutURIs, "##")
			}
			if spec.OIDC.IDTokenSignedRespAlg != "" {
				attrs["id.token.signed.response.alg"] = spec.OIDC.IDTokenSignedRespAlg
			}
		}
		if len(grants) == 0 {
			grants = []string{"authorization_code"}
		}
		if len(scopes) > 0 {
			attrs["broker.scopes"] = strings.Join(scopes, " ")
		}
		return &kcClient{
			ClientID:                  spec.Name,
			Name:                      spec.Name,
			Description:               spec.Description,
			Enabled:                   true,
			Protocol:                  "openid-connect",
			PublicClient:              publicClient,
			StandardFlowEnabled:       slices.Contains(grants, "authorization_code"),
			ImplicitFlowEnabled:       slices.Contains(grants, "implicit"),
			DirectAccessGrantsEnabled: slices.Contains(grants, "password"),
			ServiceAccountsEnabled:    !publicClient && slices.Contains(grants, "client_credentials"),
			RedirectURIs:              slices.Clone(redirects),
			Attributes:                attrs,
		}, nil

	case broker.ProtocolSAML:
		spXML, err := samlmeta.BuildSPMetadataXML(samlmeta.SPMetadataInput{
			EntityID:       spec.SAML.EntityID,
			ACSURL:         spec.SAML.ACSURL,
			SLOURL:         spec.SAML.SLOURL,
			NameIDFormat:   spec.SAML.NameIDFormat,
			CertificatePEM: spec.SAML.CertificatePEM,
		})
		if err != nil {
			return nil, err
		}

		converted, err := p.convertSAMLDescriptor(ctx, spXML)
		if err != nil {
			return nil, err
		}
		if converted.Attributes == nil {
			converted.Attributes = map[string]string{}
		}
		for k, v := range attrs {
			converted.Attributes[k] = v
		}
		converted.Attributes["saml_assertion_consumer_url_post"] = spec.SAML.ACSURL
		converted.Attributes["broker.saml.acs"] = spec.SAML.ACSURL
		if spec.SAML.SLOURL != "" {
			converted.Attributes["saml_single_logout_service_url_post"] = spec.SAML.SLOURL
			converted.Attributes["broker.saml.slo"] = spec.SAML.SLOURL
		}
		if spec.SAML.NameIDFormat != "" {
			converted.Attributes["broker.saml.nameid"] = spec.SAML.NameIDFormat
		}
		converted.ClientID = spec.SAML.EntityID
		converted.Name = spec.Name
		converted.Description = spec.Description
		converted.Enabled = true
		converted.Protocol = "saml"
		converted.BaseURL = spec.SAML.ACSURL
		converted.RedirectURIs = []string{spec.SAML.ACSURL}
		return converted, nil
	default:
		return nil, fmt.Errorf("%w: %s", broker.ErrUnsupportedProtocol, spec.Protocol)
	}
}

func (p *Provider) convertSAMLDescriptor(ctx context.Context, spXML []byte) (*kcClient, error) {
	tok, err := p.getToken(ctx)
	if err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("%s/admin/realms/%s/client-description-converter", p.baseURL, url.PathEscape(p.realm))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(spXML))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/xml")
	req.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("keycloak client-description-converter returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var kc kcClient
	if err := json.Unmarshal(raw, &kc); err != nil {
		return nil, fmt.Errorf("decode converted SAML client: %w", err)
	}
	return &kc, nil
}

func (p *Provider) toClientRecord(ctx context.Context, kc *kcClient) (*broker.ClientRecord, error) {
	issuer := fmt.Sprintf("%s/realms/%s", p.baseURL, p.realm)
	creds := broker.ClientCredentials{
		ClientID:  kc.ClientID,
		IssuerURL: issuer,
	}

	var spec broker.ClientSpec
	spec.Name = kc.Name
	if spec.Name == "" {
		spec.Name = kc.ClientID
	}
	spec.Description = kc.Description

	if kc.Protocol == "saml" {
		spec.Protocol = broker.ProtocolSAML
		acs := kc.Attributes["broker.saml.acs"]
		if acs == "" {
			acs = kc.Attributes["saml_assertion_consumer_url_post"]
		}
		if acs == "" && len(kc.RedirectURIs) > 0 {
			acs = kc.RedirectURIs[0]
		}
		slo := kc.Attributes["broker.saml.slo"]
		if slo == "" {
			slo = kc.Attributes["saml_single_logout_service_url_post"]
		}
		spec.SAML = &broker.SAMLConfig{
			EntityID:     kc.ClientID,
			ACSURL:       acs,
			SLOURL:       slo,
			NameIDFormat: kc.Attributes["broker.saml.nameid"],
		}

		idpMeta, err := p.fetchSAMLIdPMetadata(ctx)
		if err != nil {
			return nil, err
		}
		creds.IdPEntityID = idpMeta.EntityID
		creds.SSOURL = idpMeta.SSOURL
		creds.SLOURL = idpMeta.SLOURL
		creds.IdPCertificatePEM = idpMeta.CertificatePEM
		creds.IdPMetadataXML = idpMeta.RawXML
	} else {
		proto := broker.Protocol(kc.Attributes["broker.protocol"])
		if proto != broker.ProtocolOAuth2 && proto != broker.ProtocolOIDC {
			proto = broker.ProtocolOIDC
		}
		spec.Protocol = proto

		var grants []string
		if kc.StandardFlowEnabled {
			grants = append(grants, "authorization_code")
		}
		if kc.ImplicitFlowEnabled {
			grants = append(grants, "implicit")
		}
		if kc.DirectAccessGrantsEnabled {
			grants = append(grants, "password")
		}
		if kc.ServiceAccountsEnabled {
			grants = append(grants, "client_credentials")
		}
		scopes := strings.Fields(kc.Attributes["broker.scopes"])

		if proto == broker.ProtocolOAuth2 {
			spec.OAuth2 = &broker.OAuth2Config{
				RedirectURIs: slices.Clone(kc.RedirectURIs),
				GrantTypes:   grants,
				Scopes:       scopes,
				PublicClient: kc.PublicClient,
			}
		} else {
			var postLogout []string
			if rawPL := kc.Attributes["post.logout.redirect.uris"]; rawPL != "" {
				postLogout = strings.Split(rawPL, "##")
			}
			spec.OIDC = &broker.OIDCConfig{
				RedirectURIs:         slices.Clone(kc.RedirectURIs),
				PostLogoutURIs:       postLogout,
				GrantTypes:           grants,
				Scopes:               scopes,
				PublicClient:         kc.PublicClient,
				IDTokenSignedRespAlg: kc.Attributes["id.token.signed.response.alg"],
			}
			creds.AuthorizeEndpoint = issuer + "/protocol/openid-connect/auth"
			creds.JWKSURI = issuer + "/protocol/openid-connect/certs"
		}
		creds.TokenEndpoint = issuer + "/protocol/openid-connect/token"

		if !kc.PublicClient && kc.ID != "" {
			sec, err := p.fetchClientSecret(ctx, kc.ID)
			if err != nil {
				return nil, err
			}
			creds.ClientSecret = sec
		}
	}

	return &broker.ClientRecord{
		ID:          kc.ClientID,
		ProviderID:  kc.ID,
		Spec:        spec,
		Credentials: creds,
	}, nil
}

func (p *Provider) fetchClientSecret(ctx context.Context, kcUUID string) (string, error) {
	u := fmt.Sprintf("%s/%s/client-secret", p.clientsURL(), url.PathEscape(kcUUID))
	raw, status, err := p.doJSON(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("keycloak get client-secret returned HTTP %d: %s", status, strings.TrimSpace(string(raw)))
	}
	var sec kcSecretResponse
	if err := json.Unmarshal(raw, &sec); err != nil {
		return "", fmt.Errorf("decode keycloak client-secret: %w", err)
	}
	return sec.Value, nil
}

func (p *Provider) fetchSAMLIdPMetadata(ctx context.Context) (*samlmeta.IdPMetadata, error) {
	u := fmt.Sprintf("%s/realms/%s/protocol/saml/descriptor", p.baseURL, url.PathEscape(p.realm))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("keycloak SAML IdP descriptor returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return samlmeta.ParseIdPMetadataXML(raw)
}

func (p *Provider) getToken(ctx context.Context) (string, error) {
	p.mu.Lock()
	if p.accessToken != "" && time.Now().Before(p.tokenExpiry.Add(-15*time.Second)) {
		tok := p.accessToken
		p.mu.Unlock()
		return tok, nil
	}
	p.mu.Unlock()

	form := url.Values{}
	form.Set("grant_type", "password")
	form.Set("client_id", p.clientID)
	form.Set("username", p.username)
	form.Set("password", p.password)

	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", p.baseURL, url.PathEscape(p.adminRealm))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("keycloak admin login returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var tr tokenResponse
	if err := json.Unmarshal(raw, &tr); err != nil {
		return "", fmt.Errorf("decode keycloak token response: %w", err)
	}
	ttl := time.Duration(tr.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 60 * time.Second
	}

	p.mu.Lock()
	p.accessToken = tr.AccessToken
	p.tokenExpiry = time.Now().Add(ttl)
	p.mu.Unlock()
	return tr.AccessToken, nil
}

func (p *Provider) doJSON(ctx context.Context, method, targetURL string, body any) ([]byte, int, error) {
	tok, err := p.getToken(ctx)
	if err != nil {
		return nil, 0, err
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, targetURL, reader)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	rawResp, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return rawResp, resp.StatusCode, nil
}
