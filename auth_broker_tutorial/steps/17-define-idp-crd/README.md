# Step 17: Define `IdentityProvider` CRD Types & Validation

In this step, **you** edit `<project-dir>/api/v1alpha1/identityprovider_types.go` to model how the operator connects to an upstream Identity Provider.

## Key Ideas

### 1. Cross-Field Validation with CEL (`XValidation`)

OpenAPI markers like `Enum=keycloak;dcr;inmemory` validate a single field, while **CEL (`+kubebuilder:validation:XValidation`)** lets Kubernetes validate rules *across* fields before saving the object—for example, requiring `baseURL` and `realm` only when `type == 'keycloak'`:

```go
// +kubebuilder:validation:XValidation:rule="self.type != 'remote' || has(self.endpoint)",message="remote targets require endpoint"
type TargetSpec struct {
    Type     string `json:"type"`
    Endpoint string `json:"endpoint,omitempty"`
}
```

### 2. Keep Secrets Out of Custom Resource `.spec`

Never put admin passwords or tokens inline in YAML CRs. Instead, store a **`SecretReference`** (`credentialsSecretRef.name`) pointing to a Kubernetes `Secret` in the same namespace.

## Your Task

Edit `<project-dir>/api/v1alpha1/identityprovider_types.go`:

1. Define `SecretReference` with `Name string` (`json:"name"`, `MinLength=1`).
2. Define `IdentityProviderSpec`:
   - `Type string` (`json:"type"`, `+kubebuilder:validation:Enum=keycloak;dcr;inmemory`)
   - `BaseURL string` (`json:"baseURL,omitempty"`, `+optional`)
   - `Realm string` (`json:"realm,omitempty"`, `+optional`)
   - `IssuerURL string` (`json:"issuerURL,omitempty"`, `+optional`)
   - `CredentialsSecretRef *SecretReference` (`json:"credentialsSecretRef,omitempty"`, `+optional`)
   - Add two `+kubebuilder:validation:XValidation` rules on `IdentityProviderSpec` requiring `baseURL` + `realm` for `keycloak`, and `issuerURL` for `dcr`.
3. Define `IdentityProviderStatus`:
   - `ObservedGeneration int64` (`json:"observedGeneration,omitempty"`, `+optional`)
   - `SupportedProtocols []string` (`json:"supportedProtocols,omitempty"`, `+optional`)
   - `Conditions []metav1.Condition` (`json:"conditions,omitempty"`, `+listType=map`, `+listMapKey=type`, `+optional`)
4. Above `IdentityProvider`, add `+kubebuilder:subresource:status` and `+kubebuilder:printcolumn` markers for `Type`, `Ready`, and `Age`. Leave `init()` at the bottom intact.

## Verification

```bash
cd <project-dir>
make generate manifests
cd -
./steps/17-define-idp-crd/test.sh
```

> **Stuck?** Check the optional spoiler in [`solution/phase3/api/v1alpha1/identityprovider_types.go`](../../solution/phase3/api/v1alpha1/identityprovider_types.go).
