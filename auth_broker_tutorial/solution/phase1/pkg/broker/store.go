package broker

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// ClientTokenState stores per-client registration tokens needed across CLI invocations.
type ClientTokenState struct {
	RegistrationURI   string `json:"registrationURI,omitempty"`
	RegistrationToken string `json:"registrationToken,omitempty"`
}

// StateStore persists per-client DCR tokens on disk.
type StateStore struct {
	mu   sync.Mutex
	path string
}

// NewStateStore opens (or prepares) a JSON state file at path.
func NewStateStore(path string) *StateStore {
	return &StateStore{path: path}
}

// Load reads all persisted client states from disk.
func (s *StateStore) Load() (map[string]ClientTokenState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

// Save stores or updates a client's registration token state.
func (s *StateStore) Save(clientID string, st ClientTokenState) error {
	if s.path == "" || clientID == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.loadLocked()
	if err != nil {
		return err
	}
	data[clientID] = st
	return s.writeLocked(data)
}

// Delete removes a client's saved token state.
func (s *StateStore) Delete(clientID string) error {
	if s.path == "" || clientID == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.loadLocked()
	if err != nil {
		return err
	}
	delete(data, clientID)
	return s.writeLocked(data)
}

func (s *StateStore) loadLocked() (map[string]ClientTokenState, error) {
	out := map[string]ClientTokenState{}
	if s.path == "" {
		return out, nil
	}
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *StateStore) writeLocked(data map[string]ClientTokenState) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, raw, 0o600)
}
