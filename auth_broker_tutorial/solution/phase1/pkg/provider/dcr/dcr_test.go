package dcr_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider/dcr"
	"example.com/auth-broker/pkg/providertest"
)

func newMockDCRServer(t *testing.T) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	clients := map[string]map[string]any{}
	tokens := map[string]string{}
	seq := 0

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/.well-known/openid-configuration" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]string{
				"issuer":                 srv.URL,
				"authorization_endpoint": srv.URL + "/auth",
				"token_endpoint":         srv.URL + "/token",
				"registration_endpoint":  srv.URL + "/register",
				"jwks_uri":               srv.URL + "/jwks",
			})
		case r.URL.Path == "/register" && r.Method == http.MethodPost:
			if r.Header.Get("Authorization") != "Bearer test-iat" {
				http.Error(w, "invalid iat", http.StatusUnauthorized)
				return
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			seq++
			id := "dcr-client-" + string(rune('0'+seq))
			rat := "rat-" + id
			body["client_id"] = id
			body["client_secret"] = "sec-" + id
			body["registration_access_token"] = rat
			body["registration_client_uri"] = srv.URL + "/register/" + id
			clients[id] = body
			tokens[id] = rat
			mu.Unlock()

			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(body)
		case strings.HasPrefix(r.URL.Path, "/register/"):
			id := strings.TrimPrefix(r.URL.Path, "/register/")
			mu.Lock()
			defer mu.Unlock()
			c, ok := clients[id]
			if !ok {
				http.NotFound(w, r)
				return
			}
			if r.Header.Get("Authorization") != "Bearer "+tokens[id] {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			switch r.Method {
			case http.MethodGet:
				_ = json.NewEncoder(w).Encode(c)
			case http.MethodPut:
				var upd map[string]any
				if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				upd["client_id"] = id
				upd["client_secret"] = c["client_secret"]
				newRAT := tokens[id] + "-rot"
				tokens[id] = newRAT
				upd["registration_access_token"] = newRAT
				upd["registration_client_uri"] = srv.URL + "/register/" + id
				clients[id] = upd
				_ = json.NewEncoder(w).Encode(upd)
			case http.MethodDelete:
				delete(clients, id)
				delete(tokens, id)
				w.WriteHeader(http.StatusNoContent)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDCRConformanceMock(t *testing.T) {
	srv := newMockDCRServer(t)
	p, err := dcr.New(dcr.Config{
		IssuerURL:          srv.URL,
		InitialAccessToken: "test-iat",
	})
	if err != nil {
		t.Fatalf("dcr.New() failed: %v", err)
	}
	providertest.RunConformance(t, p)
}

func TestDCRRejectsSAML(t *testing.T) {
	srv := newMockDCRServer(t)
	p, err := dcr.New(dcr.Config{
		IssuerURL:          srv.URL,
		InitialAccessToken: "test-iat",
	})
	if err != nil {
		t.Fatalf("dcr.New() failed: %v", err)
	}
	_, err = p.CreateClient(context.Background(), broker.ClientSpec{
		Name:     "saml-not-supported",
		Protocol: broker.ProtocolSAML,
		SAML: &broker.SAMLConfig{
			EntityID: "urn:example:saml",
			ACSURL:   "https://app.example.com/acs",
		},
	})
	if err == nil {
		t.Fatalf("expected error for SAML on DCR provider")
	}
}

func TestDCRLiveKeycloak(t *testing.T) {
	kcURL := os.Getenv("KEYCLOAK_URL")
	iat := os.Getenv("KEYCLOAK_IAT")
	if kcURL == "" || iat == "" {
		t.Skip("set KEYCLOAK_URL and KEYCLOAK_IAT to run live Keycloak DCR conformance")
	}
	realm := os.Getenv("KEYCLOAK_REALM")
	if realm == "" {
		realm = "broker-demo"
	}
	p, err := dcr.New(dcr.Config{
		IssuerURL:          strings.TrimRight(kcURL, "/") + "/realms/" + realm,
		InitialAccessToken: iat,
	})
	if err != nil {
		t.Fatalf("dcr.New() failed: %v", err)
	}
	providertest.RunConformance(t, p)
}
