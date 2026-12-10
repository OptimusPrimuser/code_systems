package broker_test

import (
	"context"
	"path/filepath"
	"testing"

	"example.com/auth-broker/pkg/broker"
)

type stubProvider struct {
	clients map[string]broker.ClientRecord
	tokens  map[string]broker.ClientTokenState
}

func newStubProvider() *stubProvider {
	return &stubProvider{
		clients: map[string]broker.ClientRecord{},
		tokens:  map[string]broker.ClientTokenState{},
	}
}

func (s *stubProvider) Name() string               { return "stub" }
func (s *stubProvider) Ping(context.Context) error { return nil }
func (s *stubProvider) SetClientToken(id, tok, uri string) {
	s.tokens[id] = broker.ClientTokenState{RegistrationToken: tok, RegistrationURI: uri}
}
func (s *stubProvider) CreateClient(_ context.Context, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	rec := broker.ClientRecord{
		ID:   spec.Name,
		Spec: spec,
		Credentials: broker.ClientCredentials{
			ClientID:          spec.Name,
			RegistrationURI:   "http://stub/reg/" + spec.Name,
			RegistrationToken: "tok-1",
		},
	}
	s.clients[rec.ID] = rec
	s.tokens[rec.ID] = broker.ClientTokenState{RegistrationURI: rec.Credentials.RegistrationURI, RegistrationToken: "tok-1"}
	return &rec, nil
}
func (s *stubProvider) GetClient(_ context.Context, id string) (*broker.ClientRecord, error) {
	if _, ok := s.tokens[id]; !ok {
		return nil, broker.ErrNotFound
	}
	rec, ok := s.clients[id]
	if !ok {
		return nil, broker.ErrNotFound
	}
	return &rec, nil
}
func (s *stubProvider) UpdateClient(_ context.Context, id string, spec broker.ClientSpec) (*broker.ClientRecord, error) {
	rec := broker.ClientRecord{
		ID:   id,
		Spec: spec,
		Credentials: broker.ClientCredentials{
			ClientID:          id,
			RegistrationURI:   "http://stub/reg/" + id,
			RegistrationToken: "tok-2",
		},
	}
	s.clients[id] = rec
	return &rec, nil
}
func (s *stubProvider) DeleteClient(_ context.Context, id string) error {
	delete(s.clients, id)
	delete(s.tokens, id)
	return nil
}
func (s *stubProvider) ListClients(context.Context) ([]broker.ClientRecord, error) {
	out := make([]broker.ClientRecord, 0, len(s.clients))
	for _, c := range s.clients {
		out = append(out, c)
	}
	return out, nil
}

func TestServicePersistsTokensAcrossInstances(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	p1 := newStubProvider()
	svc1, err := broker.NewService(p1, broker.NewStateStore(statePath))
	if err != nil {
		t.Fatalf("NewService 1 failed: %v", err)
	}

	ctx := context.Background()
	_, err = svc1.Create(ctx, broker.ClientSpec{
		Name:     "cli-app",
		Protocol: broker.ProtocolOAuth2,
		OAuth2:   &broker.OAuth2Config{GrantTypes: []string{"client_credentials"}},
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Simulate second CLI run with a fresh provider instance loading tokens from disk.
	p2 := newStubProvider()
	p2.clients = p1.clients
	svc2, err := broker.NewService(p2, broker.NewStateStore(statePath))
	if err != nil {
		t.Fatalf("NewService 2 failed: %v", err)
	}
	got, err := svc2.Get(ctx, "cli-app")
	if err != nil {
		t.Fatalf("Get across CLI runs failed: %v", err)
	}
	if got.ID != "cli-app" {
		t.Fatalf("expected cli-app, got %q", got.ID)
	}
	if err := svc2.Delete(ctx, "cli-app"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}
