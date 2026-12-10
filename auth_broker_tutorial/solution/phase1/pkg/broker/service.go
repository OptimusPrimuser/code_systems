package broker

import (
	"context"
	"fmt"
	"slices"
)

// ClientProvider is the minimal provider contract needed by the broker Service.
type ClientProvider interface {
	Name() string
	Ping(ctx context.Context) error
	CreateClient(ctx context.Context, spec ClientSpec) (*ClientRecord, error)
	GetClient(ctx context.Context, id string) (*ClientRecord, error)
	UpdateClient(ctx context.Context, id string, spec ClientSpec) (*ClientRecord, error)
	DeleteClient(ctx context.Context, id string) error
	ListClients(ctx context.Context) ([]ClientRecord, error)
}

// TokenAwareProvider is optionally implemented by providers (like DCR) that need
// persisted registration tokens restored across process invocations.
type TokenAwareProvider interface {
	SetClientToken(clientID, token, regURI string)
}

// CapabilityProvider is optionally implemented to advertise supported protocols.
type CapabilityProvider interface {
	SupportedProtocols() []Protocol
}

// Service coordinates validation, token persistence, and provider CRUD calls.
type Service struct {
	provider ClientProvider
	store    *StateStore
}

// NewService wraps a ClientProvider and optional StateStore.
func NewService(p ClientProvider, store *StateStore) (*Service, error) {
	if p == nil {
		return nil, fmt.Errorf("provider must not be nil")
	}
	svc := &Service{provider: p, store: store}
	if store != nil {
		if tap, ok := p.(TokenAwareProvider); ok {
			states, err := store.Load()
			if err != nil {
				return nil, fmt.Errorf("load broker state store: %w", err)
			}
			for id, st := range states {
				tap.SetClientToken(id, st.RegistrationToken, st.RegistrationURI)
			}
		}
	}
	return svc, nil
}

// Ping delegates connectivity checking to the underlying provider.
func (s *Service) Ping(ctx context.Context) error {
	return s.provider.Ping(ctx)
}

// Create validates spec, checks protocol support, creates the client, and saves registration tokens.
func (s *Service) Create(ctx context.Context, spec ClientSpec) (*ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	if cp, ok := s.provider.(CapabilityProvider); ok {
		if !slices.Contains(cp.SupportedProtocols(), spec.Protocol) {
			return nil, fmt.Errorf("%w: %s", ErrUnsupportedProtocol, spec.Protocol)
		}
	}
	rec, err := s.provider.CreateClient(ctx, spec)
	if err != nil {
		return nil, err
	}
	if err := s.saveTokens(rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// Get retrieves a client by ID and updates stored tokens if rotated.
func (s *Service) Get(ctx context.Context, id string) (*ClientRecord, error) {
	rec, err := s.provider.GetClient(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.saveTokens(rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// Update validates spec, updates the client, and persists any rotated registration token.
func (s *Service) Update(ctx context.Context, id string, spec ClientSpec) (*ClientRecord, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	rec, err := s.provider.UpdateClient(ctx, id, spec)
	if err != nil {
		return nil, err
	}
	if err := s.saveTokens(rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// Delete removes a client from the provider and cleans up its local token state.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.provider.DeleteClient(ctx, id); err != nil {
		return err
	}
	if s.store != nil {
		return s.store.Delete(id)
	}
	return nil
}

// List returns all managed clients known to the provider.
func (s *Service) List(ctx context.Context) ([]ClientRecord, error) {
	return s.provider.ListClients(ctx)
}

func (s *Service) saveTokens(rec *ClientRecord) error {
	if s.store == nil || rec == nil || rec.Credentials.RegistrationToken == "" {
		return nil
	}
	return s.store.Save(rec.ID, ClientTokenState{
		RegistrationURI:   rec.Credentials.RegistrationURI,
		RegistrationToken: rec.Credentials.RegistrationToken,
	})
}
