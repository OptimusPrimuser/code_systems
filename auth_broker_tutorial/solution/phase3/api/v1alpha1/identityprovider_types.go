package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// SecretReference points to a Secret in the same namespace.
type SecretReference struct {
	// Name of the Secret holding provider credentials.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// IdentityProviderSpec defines how the operator connects to an upstream IdP.
// +kubebuilder:validation:XValidation:rule="self.type != 'keycloak' || (has(self.baseURL) && has(self.realm))",message="keycloak providers require baseURL and realm"
// +kubebuilder:validation:XValidation:rule="self.type != 'dcr' || has(self.issuerURL)",message="dcr providers require issuerURL"
type IdentityProviderSpec struct {
	// Type selects the provider driver: keycloak, dcr, or inmemory.
	// +kubebuilder:validation:Enum=keycloak;dcr;inmemory
	Type string `json:"type"`

	// BaseURL is the root URL of a Keycloak server (for example http://keycloak.idp-system.svc.cluster.local:8080).
	// +optional
	BaseURL string `json:"baseURL,omitempty"`

	// Realm is the Keycloak realm name.
	// +optional
	Realm string `json:"realm,omitempty"`

	// IssuerURL is the OIDC/OAuth2 issuer URL used by the generic dcr driver.
	// +optional
	IssuerURL string `json:"issuerURL,omitempty"`

	// CredentialsSecretRef references a Secret with username/password (keycloak) or initialAccessToken (dcr).
	// +optional
	CredentialsSecretRef *SecretReference `json:"credentialsSecretRef,omitempty"`
}

// IdentityProviderStatus reports connectivity and readiness of the upstream IdP.
type IdentityProviderStatus struct {
	// ObservedGeneration reflects the .metadata.generation most recently reconciled.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// SupportedProtocols lists the protocols supported by this provider driver.
	// +optional
	SupportedProtocols []string `json:"supportedProtocols,omitempty"`

	// Conditions represent the latest available observations of the provider's state.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.spec.type`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// IdentityProvider is the Schema for the identityproviders API.
type IdentityProvider struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   IdentityProviderSpec   `json:"spec"`
	Status IdentityProviderStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// IdentityProviderList contains a list of IdentityProvider.
type IdentityProviderList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []IdentityProvider `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &IdentityProvider{}, &IdentityProviderList{})
		return nil
	})
}
