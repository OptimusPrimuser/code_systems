package provider

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"example.com/auth-broker/pkg/broker"
)

// Capabilities describes which protocols and operations a Provider supports.
type Capabilities struct {
	Protocols []broker.Protocol
}

// Supports reports whether the given protocol is listed in Capabilities.
func (c Capabilities) Supports(p broker.Protocol) bool {
	return slices.Contains(c.Protocols, p)
}

// Provider defines the uniform CRUD contract implemented by every IdP driver.
type Provider interface {
	Name() string
	Capabilities() Capabilities
	Ping(ctx context.Context) error
	CreateClient(ctx context.Context, spec broker.ClientSpec) (*broker.ClientRecord, error)
	GetClient(ctx context.Context, id string) (*broker.ClientRecord, error)
	UpdateClient(ctx context.Context, id string, spec broker.ClientSpec) (*broker.ClientRecord, error)
	DeleteClient(ctx context.Context, id string) error
	ListClients(ctx context.Context) ([]broker.ClientRecord, error)
}

// Factory constructs a Provider from a key/value configuration map.
type Factory func(cfg map[string]string) (Provider, error)

// Registry stores named Provider factories.
type Registry struct {
	mu        sync.RWMutex
	factories map[string]Factory
}

// NewRegistry creates an empty Provider registry.
func NewRegistry() *Registry {
	return &Registry{
		factories: make(map[string]Factory),
	}
}

// Register binds a provider type name to a Factory.
func (r *Registry) Register(kind string, fn Factory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[kind] = fn
}

// Build instantiates a registered Provider by type name.
func (r *Registry) Build(kind string, cfg map[string]string) (Provider, error) {
	r.mu.RLock()
	fn, ok := r.factories[kind]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown provider type %q", kind)
	}
	return fn(cfg)
}

// Names returns all registered provider type names.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.factories))
	for k := range r.factories {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
