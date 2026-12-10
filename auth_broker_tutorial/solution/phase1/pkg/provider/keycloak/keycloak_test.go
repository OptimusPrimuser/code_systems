package keycloak_test

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"example.com/auth-broker/pkg/provider/keycloak"
	"example.com/auth-broker/pkg/providertest"
	"example.com/auth-broker/pkg/samlmeta"
)

func newMockKeycloakServer(t *testing.T) *httptest.Server {
	t.Helper()
	certPEM, _, err := samlmeta.GenerateSelfSignedCert("idp.local")
	if err != nil {
		t.Fatalf("GenerateSelfSignedCert failed: %v", err)
	}
	b64Cert := strings.ReplaceAll(strings.Split(strings.Split(certPEM, "-----BEGIN CERTIFICATE-----")[1], "-----END CERTIFICATE-----")[0], "\n", "")

	var mu sync.Mutex
	byUUID := map[string]map[string]any{}
	seq := 0

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/realms/master/protocol/openid-connect/token" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "mock-admin-jwt",
				"expires_in":   300,
			})
		case r.URL.Path == "/admin/realms/broker-demo" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"realm": "broker-demo", "enabled": true})
		case r.URL.Path == "/realms/broker-demo/protocol/saml/descriptor" && r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "application/xml")
			_, _ = fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata" entityID="%s/realms/broker-demo">
  <IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
    <KeyDescriptor use="signing"><KeyInfo xmlns="http://www.w3.org/2000/09/xmldsig#"><X509Data><X509Certificate>%s</X509Certificate></X509Data></KeyInfo></KeyDescriptor>
    <SingleLogoutService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="%s/realms/broker-demo/protocol/saml"/>
    <SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="%s/realms/broker-demo/protocol/saml"/>
  </IDPSSODescriptor>
</EntityDescriptor>`, srv.URL, b64Cert, srv.URL, srv.URL)
		case r.URL.Path == "/admin/realms/broker-demo/client-description-converter" && r.Method == http.MethodPost:
			raw, _ := io.ReadAll(r.Body)
			var doc struct {
				EntityID string `xml:"entityID,attr"`
			}
			if err := xml.Unmarshal(raw, &doc); err != nil || doc.EntityID == "" {
				http.Error(w, "bad xml", http.StatusBadRequest)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"clientId":   doc.EntityID,
				"protocol":   "saml",
				"attributes": map[string]string{},
			})
		case r.URL.Path == "/admin/realms/broker-demo/clients" && r.Method == http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			for _, existing := range byUUID {
				if existing["clientId"] == body["clientId"] {
					mu.Unlock()
					http.Error(w, "conflict", http.StatusConflict)
					return
				}
			}
			seq++
			uuid := fmt.Sprintf("uuid-%d", seq)
			body["id"] = uuid
			byUUID[uuid] = body
			mu.Unlock()
			w.Header().Set("Location", srv.URL+"/admin/realms/broker-demo/clients/"+uuid)
			w.WriteHeader(http.StatusCreated)
		case r.URL.Path == "/admin/realms/broker-demo/clients" && r.Method == http.MethodGet:
			q := r.URL.Query().Get("clientId")
			mu.Lock()
			out := make([]map[string]any, 0)
			for _, c := range byUUID {
				if q == "" || c["clientId"] == q {
					out = append(out, c)
				}
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(out)
		case strings.HasPrefix(r.URL.Path, "/admin/realms/broker-demo/clients/"):
			rest := strings.TrimPrefix(r.URL.Path, "/admin/realms/broker-demo/clients/")
			if strings.HasSuffix(rest, "/client-secret") && r.Method == http.MethodGet {
				uuid := strings.TrimSuffix(rest, "/client-secret")
				mu.Lock()
				_, ok := byUUID[uuid]
				mu.Unlock()
				if !ok {
					http.NotFound(w, r)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"type": "secret", "value": "kc-secret-" + uuid})
				return
			}
			uuid := rest
			mu.Lock()
			_, ok := byUUID[uuid]
			if !ok {
				mu.Unlock()
				http.NotFound(w, r)
				return
			}
			switch r.Method {
			case http.MethodPut:
				var upd map[string]any
				_ = json.NewDecoder(r.Body).Decode(&upd)
				upd["id"] = uuid
				byUUID[uuid] = upd
				mu.Unlock()
				w.WriteHeader(http.StatusNoContent)
			case http.MethodDelete:
				delete(byUUID, uuid)
				mu.Unlock()
				w.WriteHeader(http.StatusNoContent)
			default:
				mu.Unlock()
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestKeycloakConformanceMock(t *testing.T) {
	srv := newMockKeycloakServer(t)
	p, err := keycloak.New(keycloak.Config{
		BaseURL:  srv.URL,
		Realm:    "broker-demo",
		Username: "admin",
		Password: "admin",
	})
	if err != nil {
		t.Fatalf("keycloak.New() failed: %v", err)
	}
	providertest.RunConformance(t, p)
}

func TestKeycloakLiveConformance(t *testing.T) {
	kcURL := os.Getenv("KEYCLOAK_URL")
	if kcURL == "" {
		t.Skip("set KEYCLOAK_URL to run live Keycloak conformance tests")
	}
	realm := os.Getenv("KEYCLOAK_REALM")
	if realm == "" {
		realm = "broker-demo"
	}
	user := os.Getenv("KEYCLOAK_ADMIN")
	if user == "" {
		user = "admin"
	}
	pass := os.Getenv("KEYCLOAK_ADMIN_PASSWORD")
	if pass == "" {
		pass = "admin"
	}
	p, err := keycloak.New(keycloak.Config{
		BaseURL:  kcURL,
		Realm:    realm,
		Username: user,
		Password: pass,
	})
	if err != nil {
		t.Fatalf("keycloak.New() failed: %v", err)
	}
	providertest.RunConformance(t, p)
}
