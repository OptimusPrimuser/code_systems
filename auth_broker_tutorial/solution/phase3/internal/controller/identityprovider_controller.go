package controller

import (
	"context"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	identityv1alpha1 "example.com/auth-broker/api/v1alpha1"
)

// IdentityProviderReconciler reconciles an IdentityProvider object.
type IdentityProviderReconciler struct {
	client.Client
	Scheme          *runtime.Scheme
	ProviderBuilder ProviderBuilder
}

// +kubebuilder:rbac:groups=identity.example.com,resources=identityproviders,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=identity.example.com,resources=identityproviders/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=identity.example.com,resources=identityproviders/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

// Reconcile verifies connectivity to the upstream IdP and records Ready status.
func (r *IdentityProviderReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := logf.FromContext(ctx)

	idp := &identityv1alpha1.IdentityProvider{}
	if err := r.Get(ctx, req.NamespacedName, idp); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	builder := r.ProviderBuilder
	if builder == nil {
		builder = &DefaultProviderBuilder{}
	}

	prov, err := builder.Build(ctx, r.Client, idp)
	if err != nil {
		return r.setReadyStatus(ctx, idp, metav1.ConditionFalse, "ConfigError", err.Error(), nil, 15*time.Second)
	}

	if err := prov.Ping(ctx); err != nil {
		logger.Info("IdentityProvider ping failed", "name", idp.Name, "error", err.Error())
		return r.setReadyStatus(ctx, idp, metav1.ConditionFalse, "Unreachable", err.Error(), nil, 15*time.Second)
	}

	caps := prov.Capabilities()
	protos := make([]string, 0, len(caps.Protocols))
	for _, p := range caps.Protocols {
		protos = append(protos, string(p))
	}
	return r.setReadyStatus(ctx, idp, metav1.ConditionTrue, "Connected", "Upstream IdentityProvider is reachable", protos, 60*time.Second)
}

func (r *IdentityProviderReconciler) setReadyStatus(
	ctx context.Context,
	idp *identityv1alpha1.IdentityProvider,
	status metav1.ConditionStatus,
	reason, message string,
	protos []string,
	requeue time.Duration,
) (ctrl.Result, error) {
	idp.Status.ObservedGeneration = idp.Generation
	idp.Status.SupportedProtocols = protos
	meta.SetStatusCondition(&idp.Status.Conditions, metav1.Condition{
		Type:               "Ready",
		Status:             status,
		ObservedGeneration: idp.Generation,
		Reason:             reason,
		Message:            message,
	})
	if err := r.Status().Update(ctx, idp); err != nil {
		if apierrors.IsConflict(err) {
			return ctrl.Result{RequeueAfter: time.Second}, nil
		}
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: requeue}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *IdentityProviderReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&identityv1alpha1.IdentityProvider{}).
		Named("identityprovider").
		Complete(r)
}
