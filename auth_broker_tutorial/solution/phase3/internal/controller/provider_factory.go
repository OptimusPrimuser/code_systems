package controller

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	identityv1alpha1 "example.com/auth-broker/api/v1alpha1"
	"example.com/auth-broker/pkg/provider"
	"example.com/auth-broker/pkg/provider/dcr"
	"example.com/auth-broker/pkg/provider/inmemory"
	"example.com/auth-broker/pkg/provider/keycloak"
)

// ProviderBuilder instantiates a Phase 1 provider.Provider from an IdentityProvider CR.
type ProviderBuilder interface {
	Build(ctx context.Context, k8s client.Client, idp *identityv1alpha1.IdentityProvider) (provider.Provider, error)
}

// DefaultProviderBuilder constructs keycloak, dcr, or inmemory drivers using Kubernetes Secrets.
type DefaultProviderBuilder struct {
	InMemory provider.Provider
}

// Build reads any referenced credentials Secret and returns the matching provider driver.
func (b *DefaultProviderBuilder) Build(ctx context.Context, k8s client.Client, idp *identityv1alpha1.IdentityProvider) (provider.Provider, error) {
	creds := map[string]string{}
	if idp.Spec.CredentialsSecretRef != nil {
		sec := &corev1.Secret{}
		key := types.NamespacedName{Name: idp.Spec.CredentialsSecretRef.Name, Namespace: idp.Namespace}
		if err := k8s.Get(ctx, key, sec); err != nil {
			return nil, fmt.Errorf("read credentials secret %q: %w", key.Name, err)
		}
		for k, v := range sec.Data {
			creds[k] = string(v)
		}
	}

	switch idp.Spec.Type {
	case "keycloak":
		return keycloak.New(keycloak.Config{
			BaseURL:  idp.Spec.BaseURL,
			Realm:    idp.Spec.Realm,
			Username: creds["username"],
			Password: creds["password"],
		})
	case "dcr":
		return dcr.New(dcr.Config{
			IssuerURL:          idp.Spec.IssuerURL,
			InitialAccessToken: creds["initialAccessToken"],
		})
	case "inmemory":
		if b != nil && b.InMemory != nil {
			return b.InMemory, nil
		}
		return inmemory.New(), nil
	default:
		return nil, fmt.Errorf("unsupported IdentityProvider type %q", idp.Spec.Type)
	}
}
