package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// OAuth2ClientSpec defines OAuth 2.0 client settings inside an AuthClient CR.
type OAuth2ClientSpec struct {
	// +optional
	RedirectURIs []string `json:"redirectURIs,omitempty"`
	// +optional
	GrantTypes []string `json:"grantTypes,omitempty"`
	// +optional
	Scopes []string `json:"scopes,omitempty"`
	// +optional
	PublicClient bool `json:"publicClient,omitempty"`
}

// OIDCClientSpec defines OpenID Connect client settings inside an AuthClient CR.
type OIDCClientSpec struct {
	// +optional
	RedirectURIs []string `json:"redirectURIs,omitempty"`
	// +optional
	PostLogoutURIs []string `json:"postLogoutURIs,omitempty"`
	// +optional
	GrantTypes []string `json:"grantTypes,omitempty"`
	// +optional
	Scopes []string `json:"scopes,omitempty"`
	// +optional
	PublicClient bool `json:"publicClient,omitempty"`
	// +optional
	IDTokenSignedRespAlg string `json:"idTokenSignedResponseAlg,omitempty"`
}

// SAMLClientSpec defines SAML 2.0 Service Provider settings inside an AuthClient CR.
type SAMLClientSpec struct {
	// +kubebuilder:validation:MinLength=1
	EntityID string `json:"entityID"`
	// +kubebuilder:validation:MinLength=1
	ACSURL string `json:"acsURL"`
	// +optional
	SLOURL string `json:"sloURL,omitempty"`
	// +optional
	NameIDFormat string `json:"nameIDFormat,omitempty"`
	// +optional
	CertificatePEM string `json:"certificatePEM,omitempty"`
}

// AuthClientSpec defines the desired state of an AuthClient.
// +kubebuilder:validation:XValidation:rule="self.protocol != 'oauth2' || (has(self.oauth2) && !has(self.oidc) && !has(self.saml))",message="protocol oauth2 requires oauth2 config and forbids oidc/saml blocks"
// +kubebuilder:validation:XValidation:rule="self.protocol != 'oidc' || (has(self.oidc) && !has(self.oauth2) && !has(self.saml))",message="protocol oidc requires oidc config and forbids oauth2/saml blocks"
// +kubebuilder:validation:XValidation:rule="self.protocol != 'saml' || (has(self.saml) && !has(self.oauth2) && !has(self.oidc))",message="protocol saml requires saml config and forbids oauth2/oidc blocks"
type AuthClientSpec struct {
	// ProviderRef names the IdentityProvider CR in the same namespace.
	// +kubebuilder:validation:MinLength=1
	ProviderRef string `json:"providerRef"`

	// Protocol selects oauth2, oidc, or saml.
	// +kubebuilder:validation:Enum=oauth2;oidc;saml
	Protocol string `json:"protocol"`

	// ClientName overrides the upstream client name/ID (defaults to metadata.name if omitted).
	// +optional
	ClientName string `json:"clientName,omitempty"`

	// Description documents the client registration in the upstream IdP.
	// +optional
	Description string `json:"description,omitempty"`

	// OutputSecretName names the Secret created in the same namespace to hold credentials/metadata.
	// +kubebuilder:validation:MinLength=1
	OutputSecretName string `json:"outputSecretName"`

	// SyncInterval controls periodic drift resync with the upstream IdP.
	// +optional
	// +kubebuilder:default="15s"
	SyncInterval string `json:"syncInterval,omitempty"`

	// +optional
	OAuth2 *OAuth2ClientSpec `json:"oauth2,omitempty"`
	// +optional
	OIDC *OIDCClientSpec `json:"oidc,omitempty"`
	// +optional
	SAML *SAMLClientSpec `json:"saml,omitempty"`
}

// AuthClientStatus defines the observed state of an AuthClient (never store secrets here).
type AuthClientStatus struct {
	// ClientID is the upstream client identifier assigned or confirmed by the IdP.
	// +optional
	ClientID string `json:"clientID,omitempty"`

	// OutputSecretName records the Secret holding credentials or SAML IdP metadata.
	// +optional
	OutputSecretName string `json:"outputSecretName,omitempty"`

	// ObservedGeneration reflects the .metadata.generation most recently reconciled.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Conditions represent the latest available observations of the AuthClient's state.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Protocol",type=string,JSONPath=`.spec.protocol`
// +kubebuilder:printcolumn:name="ClientID",type=string,JSONPath=`.status.clientID`
// +kubebuilder:printcolumn:name="Secret",type=string,JSONPath=`.status.outputSecretName`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// AuthClient is the Schema for the authclients API.
type AuthClient struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitzero"`

	Spec   AuthClientSpec   `json:"spec"`
	Status AuthClientStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// AuthClientList contains a list of AuthClient.
type AuthClientList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []AuthClient `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &AuthClient{}, &AuthClientList{})
		return nil
	})
}
