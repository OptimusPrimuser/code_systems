package controller

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	identityv1alpha1 "example.com/auth-broker/api/v1alpha1"
	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider"
)

const authClientFinalizer = "identity.example.com/client-cleanup"

// AuthClientReconciler reconciles an AuthClient object.
type AuthClientReconciler struct {
	client.Client
	Scheme          *runtime.Scheme
	ProviderBuilder ProviderBuilder
}

// +kubebuilder:rbac:groups=identity.example.com,resources=authclients,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=identity.example.com,resources=authclients/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=identity.example.com,resources=authclients/finalizers,verbs=update
// +kubebuilder:rbac:groups=identity.example.com,resources=identityproviders,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete

// Reconcile synchronizes an AuthClient CR with the upstream IdentityProvider and output Secret.
func (r *AuthClientReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := logf.FromContext(ctx)

	ac := &identityv1alpha1.AuthClient{}
	if err := r.Get(ctx, req.NamespacedName, ac); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !ac.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, ac)
	}

	if !controllerutil.ContainsFinalizer(ac, authClientFinalizer) {
		controllerutil.AddFinalizer(ac, authClientFinalizer)
		if err := r.Update(ctx, ac); err != nil {
			if apierrors.IsConflict(err) {
				return ctrl.Result{RequeueAfter: time.Second}, nil
			}
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	syncInterval, err := time.ParseDuration(ac.Spec.SyncInterval)
	if err != nil || syncInterval <= 0 {
		return r.setStatus(ctx, ac, metav1.ConditionFalse, "InvalidSyncInterval", fmt.Sprintf("invalid syncInterval %q", ac.Spec.SyncInterval), 0)
	}

	idp := &identityv1alpha1.IdentityProvider{}
	if err := r.Get(ctx, types.NamespacedName{Name: ac.Spec.ProviderRef, Namespace: ac.Namespace}, idp); err != nil {
		return r.setStatus(ctx, ac, metav1.ConditionFalse, "ProviderNotFound", err.Error(), 10*time.Second)
	}

	builder := r.ProviderBuilder
	if builder == nil {
		builder = &DefaultProviderBuilder{}
	}
	prov, err := builder.Build(ctx, r.Client, idp)
	if err != nil {
		return r.setStatus(ctx, ac, metav1.ConditionFalse, "ProviderBuildError", err.Error(), 10*time.Second)
	}

	spec, err := crToClientSpec(ac)
	if err != nil {
		return r.setStatus(ctx, ac, metav1.ConditionFalse, "InvalidSpec", err.Error(), 0)
	}
	if !prov.Capabilities().Supports(spec.Protocol) {
		return r.setStatus(ctx, ac, metav1.ConditionFalse, "UnsupportedProtocol", fmt.Sprintf("provider %q does not support %s", prov.Name(), spec.Protocol), 0)
	}

	r.restoreDCRTokenIfAny(ctx, prov, ac)

	rec, err := r.syncUpstreamClient(ctx, prov, ac, spec)
	if err != nil {
		logger.Info("Upstream client sync failed", "authClient", ac.Name, "error", err.Error())
		return r.setStatus(ctx, ac, metav1.ConditionFalse, "SyncFailed", err.Error(), 10*time.Second)
	}

	if err := r.reconcileOutputSecret(ctx, ac, rec); err != nil {
		return r.setStatus(ctx, ac, metav1.ConditionFalse, "SecretWriteFailed", err.Error(), 5*time.Second)
	}

	ac.Status.ClientID = rec.ID
	ac.Status.OutputSecretName = ac.Spec.OutputSecretName
	return r.setStatus(ctx, ac, metav1.ConditionTrue, "Synced", "Client synchronized with IdentityProvider", syncInterval)
}

func (r *AuthClientReconciler) reconcileDelete(ctx context.Context, ac *identityv1alpha1.AuthClient) (ctrl.Result, error) {
	if !controllerutil.ContainsFinalizer(ac, authClientFinalizer) {
		return ctrl.Result{}, nil
	}

	if ac.Status.ClientID != "" {
		idp := &identityv1alpha1.IdentityProvider{}
		if err := r.Get(ctx, types.NamespacedName{Name: ac.Spec.ProviderRef, Namespace: ac.Namespace}, idp); err == nil {
			builder := r.ProviderBuilder
			if builder == nil {
				builder = &DefaultProviderBuilder{}
			}
			if prov, err := builder.Build(ctx, r.Client, idp); err == nil {
				r.restoreDCRTokenIfAny(ctx, prov, ac)
				if err := prov.DeleteClient(ctx, ac.Status.ClientID); err != nil && !errors.Is(err, broker.ErrNotFound) {
					return ctrl.Result{RequeueAfter: 5 * time.Second}, err
				}
			}
		} else if !apierrors.IsNotFound(err) {
			return ctrl.Result{}, err
		}
	}

	controllerutil.RemoveFinalizer(ac, authClientFinalizer)
	if err := r.Update(ctx, ac); err != nil {
		if apierrors.IsConflict(err) {
			return ctrl.Result{RequeueAfter: time.Second}, nil
		}
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (r *AuthClientReconciler) syncUpstreamClient(
	ctx context.Context,
	prov provider.Provider,
	ac *identityv1alpha1.AuthClient,
	desired broker.ClientSpec,
) (*broker.ClientRecord, error) {
	lookupID := ac.Status.ClientID
	if lookupID == "" {
		lookupID = desiredIDForSpec(desired)
	}

	existing, err := prov.GetClient(ctx, lookupID)
	if err != nil {
		if !errors.Is(err, broker.ErrNotFound) {
			return nil, err
		}
		return prov.CreateClient(ctx, desired)
	}

	if specsDiffer(existing.Spec, desired) {
		return prov.UpdateClient(ctx, existing.ID, desired)
	}
	return existing, nil
}

func (r *AuthClientReconciler) restoreDCRTokenIfAny(ctx context.Context, prov provider.Provider, ac *identityv1alpha1.AuthClient) {
	tap, ok := prov.(broker.TokenAwareProvider)
	if !ok || ac.Status.ClientID == "" || ac.Spec.OutputSecretName == "" {
		return
	}
	sec := &corev1.Secret{}
	if err := r.Get(ctx, types.NamespacedName{Name: ac.Spec.OutputSecretName, Namespace: ac.Namespace}, sec); err != nil {
		return
	}
	tok := string(sec.Data["registration_access_token"])
	uri := string(sec.Data["registration_client_uri"])
	if tok != "" {
		tap.SetClientToken(ac.Status.ClientID, tok, uri)
	}
}

func (r *AuthClientReconciler) reconcileOutputSecret(ctx context.Context, ac *identityv1alpha1.AuthClient, rec *broker.ClientRecord) error {
	sec := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ac.Spec.OutputSecretName,
			Namespace: ac.Namespace,
		},
	}
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, sec, func() error {
		if sec.Labels == nil {
			sec.Labels = map[string]string{}
		}
		sec.Labels["app.kubernetes.io/managed-by"] = "auth-broker-operator"
		sec.Type = corev1.SecretTypeOpaque
		data := map[string][]byte{
			"client_id": []byte(rec.Credentials.ClientID),
		}
		setIfNonEmpty(data, "client_secret", rec.Credentials.ClientSecret)
		setIfNonEmpty(data, "issuer_url", rec.Credentials.IssuerURL)
		setIfNonEmpty(data, "token_endpoint", rec.Credentials.TokenEndpoint)
		setIfNonEmpty(data, "authorization_endpoint", rec.Credentials.AuthorizeEndpoint)
		setIfNonEmpty(data, "jwks_uri", rec.Credentials.JWKSURI)
		setIfNonEmpty(data, "registration_client_uri", rec.Credentials.RegistrationURI)
		setIfNonEmpty(data, "registration_access_token", rec.Credentials.RegistrationToken)
		setIfNonEmpty(data, "idp_entity_id", rec.Credentials.IdPEntityID)
		setIfNonEmpty(data, "sso_url", rec.Credentials.SSOURL)
		setIfNonEmpty(data, "slo_url", rec.Credentials.SLOURL)
		setIfNonEmpty(data, "idp_certificate_pem", rec.Credentials.IdPCertificatePEM)
		setIfNonEmpty(data, "idp_metadata_xml", rec.Credentials.IdPMetadataXML)
		sec.Data = data
		return controllerutil.SetControllerReference(ac, sec, r.Scheme)
	})
	return err
}

func (r *AuthClientReconciler) setStatus(
	ctx context.Context,
	ac *identityv1alpha1.AuthClient,
	status metav1.ConditionStatus,
	reason, message string,
	requeue time.Duration,
) (ctrl.Result, error) {
	ac.Status.ObservedGeneration = ac.Generation
	meta.SetStatusCondition(&ac.Status.Conditions, metav1.Condition{
		Type:               "Ready",
		Status:             status,
		ObservedGeneration: ac.Generation,
		Reason:             reason,
		Message:            message,
	})
	if err := r.Status().Update(ctx, ac); err != nil {
		if apierrors.IsConflict(err) {
			return ctrl.Result{RequeueAfter: time.Second}, nil
		}
		return ctrl.Result{}, err
	}
	if requeue > 0 {
		return ctrl.Result{RequeueAfter: requeue}, nil
	}
	return ctrl.Result{}, nil
}

func (r *AuthClientReconciler) requestsForProvider(ctx context.Context, obj client.Object) []reconcile.Request {
	list := &identityv1alpha1.AuthClientList{}
	if err := r.List(ctx, list, client.InNamespace(obj.GetNamespace())); err != nil {
		return nil
	}
	var reqs []reconcile.Request
	for i := range list.Items {
		if list.Items[i].Spec.ProviderRef == obj.GetName() {
			reqs = append(reqs, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Name:      list.Items[i].Name,
					Namespace: list.Items[i].Namespace,
				},
			})
		}
	}
	return reqs
}

// SetupWithManager sets up the controller with the Manager.
func (r *AuthClientReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&identityv1alpha1.AuthClient{}).
		Owns(&corev1.Secret{}).
		Watches(&identityv1alpha1.IdentityProvider{}, handler.EnqueueRequestsFromMapFunc(r.requestsForProvider)).
		Named("authclient").
		Complete(r)
}

func crToClientSpec(ac *identityv1alpha1.AuthClient) (broker.ClientSpec, error) {
	name := ac.Spec.ClientName
	if name == "" {
		name = ac.Name
	}
	spec := broker.ClientSpec{
		Name:        name,
		Description: ac.Spec.Description,
		Protocol:    broker.Protocol(ac.Spec.Protocol),
	}
	switch spec.Protocol {
	case broker.ProtocolOAuth2:
		if ac.Spec.OAuth2 == nil {
			return broker.ClientSpec{}, fmt.Errorf("spec.oauth2 is required")
		}
		spec.OAuth2 = &broker.OAuth2Config{
			RedirectURIs: slices.Clone(ac.Spec.OAuth2.RedirectURIs),
			GrantTypes:   slices.Clone(ac.Spec.OAuth2.GrantTypes),
			Scopes:       slices.Clone(ac.Spec.OAuth2.Scopes),
			PublicClient: ac.Spec.OAuth2.PublicClient,
		}
	case broker.ProtocolOIDC:
		if ac.Spec.OIDC == nil {
			return broker.ClientSpec{}, fmt.Errorf("spec.oidc is required")
		}
		spec.OIDC = &broker.OIDCConfig{
			RedirectURIs:         slices.Clone(ac.Spec.OIDC.RedirectURIs),
			PostLogoutURIs:       slices.Clone(ac.Spec.OIDC.PostLogoutURIs),
			GrantTypes:           slices.Clone(ac.Spec.OIDC.GrantTypes),
			Scopes:               slices.Clone(ac.Spec.OIDC.Scopes),
			PublicClient:         ac.Spec.OIDC.PublicClient,
			IDTokenSignedRespAlg: ac.Spec.OIDC.IDTokenSignedRespAlg,
		}
	case broker.ProtocolSAML:
		if ac.Spec.SAML == nil {
			return broker.ClientSpec{}, fmt.Errorf("spec.saml is required")
		}
		spec.SAML = &broker.SAMLConfig{
			EntityID:       ac.Spec.SAML.EntityID,
			ACSURL:         ac.Spec.SAML.ACSURL,
			SLOURL:         ac.Spec.SAML.SLOURL,
			NameIDFormat:   ac.Spec.SAML.NameIDFormat,
			CertificatePEM: ac.Spec.SAML.CertificatePEM,
		}
	}
	return spec, spec.Validate()
}

func desiredIDForSpec(spec broker.ClientSpec) string {
	if spec.Protocol == broker.ProtocolSAML && spec.SAML != nil {
		return spec.SAML.EntityID
	}
	return spec.Name
}

func specsDiffer(a, b broker.ClientSpec) bool {
	if a.Name != b.Name || a.Description != b.Description || a.Protocol != b.Protocol {
		return true
	}
	switch b.Protocol {
	case broker.ProtocolOAuth2:
		if a.OAuth2 == nil || b.OAuth2 == nil {
			return a.OAuth2 != b.OAuth2
		}
		return a.OAuth2.PublicClient != b.OAuth2.PublicClient ||
			!slicesEqualUnordered(a.OAuth2.RedirectURIs, b.OAuth2.RedirectURIs) ||
			!slicesEqualUnordered(a.OAuth2.GrantTypes, b.OAuth2.GrantTypes) ||
			!slicesEqualUnordered(a.OAuth2.Scopes, b.OAuth2.Scopes)
	case broker.ProtocolOIDC:
		if a.OIDC == nil || b.OIDC == nil {
			return a.OIDC != b.OIDC
		}
		return a.OIDC.PublicClient != b.OIDC.PublicClient ||
			a.OIDC.IDTokenSignedRespAlg != b.OIDC.IDTokenSignedRespAlg ||
			!slicesEqualUnordered(a.OIDC.RedirectURIs, b.OIDC.RedirectURIs) ||
			!slicesEqualUnordered(a.OIDC.PostLogoutURIs, b.OIDC.PostLogoutURIs) ||
			!slicesEqualUnordered(a.OIDC.GrantTypes, b.OIDC.GrantTypes) ||
			!slicesEqualUnordered(a.OIDC.Scopes, b.OIDC.Scopes)
	case broker.ProtocolSAML:
		if a.SAML == nil || b.SAML == nil {
			return a.SAML != b.SAML
		}
		return a.SAML.EntityID != b.SAML.EntityID ||
			a.SAML.ACSURL != b.SAML.ACSURL ||
			a.SAML.SLOURL != b.SAML.SLOURL ||
			a.SAML.NameIDFormat != b.SAML.NameIDFormat
	}
	return false
}

func slicesEqualUnordered(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	ca := slices.Clone(a)
	cb := slices.Clone(b)
	slices.Sort(ca)
	slices.Sort(cb)
	return slices.Equal(ca, cb)
}

func setIfNonEmpty(m map[string][]byte, key, val string) {
	if val != "" {
		m[key] = []byte(val)
	}
}
