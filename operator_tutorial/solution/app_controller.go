/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	webappv1alpha1 "example.com/app-operator/api/v1alpha1"
)

// AppReconciler reconciles an App object.
type AppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=webapp.example.com,resources=apps,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=webapp.example.com,resources=apps/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=webapp.example.com,resources=apps/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch

// Reconcile aligns the cluster state (Deployment, Service, and App status) with the App spec.
func (r *AppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	app := &webappv1alpha1.App{}
	if err := r.Get(ctx, req.NamespacedName, app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	labels := map[string]string{
		"app.kubernetes.io/name":       app.Name,
		"app.kubernetes.io/managed-by": "app-operator",
	}

	// Kubernetes populates defaults from the CRD (+kubebuilder:default); fail loudly
	// instead of duplicating default values in a second place.
	if app.Spec.Replicas == nil {
		return ctrl.Result{}, fmt.Errorf("spec.replicas must not be nil")
	}
	replicas := *app.Spec.Replicas
	port := app.Spec.Port

	// Reconcile the owned Deployment.
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
		},
	}
	depOp, err := controllerutil.CreateOrUpdate(ctx, r.Client, dep, func() error {
		// Deployment.Spec.Selector is immutable after creation.
		if dep.CreationTimestamp.IsZero() {
			dep.Spec.Selector = &metav1.LabelSelector{
				MatchLabels: labels,
			}
		}

		dep.Labels = labels
		dep.Spec.Replicas = &replicas
		dep.Spec.Template.Labels = labels
		dep.Spec.Template.Spec.Containers = []corev1.Container{
			{
				Name:  "app",
				Image: app.Spec.Image,
				Ports: []corev1.ContainerPort{
					{
						Name:          "http",
						ContainerPort: port,
						Protocol:      corev1.ProtocolTCP,
					},
				},
			},
		}

		return controllerutil.SetControllerReference(app, dep, r.Scheme)
	})
	if err != nil {
		return ctrl.Result{}, err
	}
	logger.Info("Reconciled Deployment", "operation", depOp, "deployment", dep.Name)

	// Reconcile the owned Service (preserve any server-assigned ClusterIP).
	svc := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      app.Name,
			Namespace: app.Namespace,
		},
	}
	svcOp, err := controllerutil.CreateOrUpdate(ctx, r.Client, svc, func() error {
		svc.Labels = labels
		svc.Spec.Selector = labels
		svc.Spec.Ports = []corev1.ServicePort{
			{
				Name:       "http",
				Port:       port,
				TargetPort: intstr.FromInt32(port),
				Protocol:   corev1.ProtocolTCP,
			},
		}

		return controllerutil.SetControllerReference(app, svc, r.Scheme)
	})
	if err != nil {
		return ctrl.Result{}, err
	}
	logger.Info("Reconciled Service", "operation", svcOp, "service", svc.Name)

	// Update App status from the Deployment's observed state.
	app.Status.AvailableReplicas = dep.Status.AvailableReplicas

	condStatus := metav1.ConditionFalse
	reason := "Progressing"
	message := fmt.Sprintf("%d/%d replicas available", dep.Status.AvailableReplicas, replicas)
	if dep.Status.AvailableReplicas == replicas {
		condStatus = metav1.ConditionTrue
		reason = "AllReplicasAvailable"
		message = "All desired replicas are available"
	}

	meta.SetStatusCondition(&app.Status.Conditions, metav1.Condition{
		Type:               "Available",
		Status:             condStatus,
		ObservedGeneration: app.Generation,
		Reason:             reason,
		Message:            message,
	})

	if err := r.Status().Update(ctx, app); err != nil {
		if apierrors.IsConflict(err) {
			return ctrl.Result{RequeueAfter: time.Second}, nil
		}
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *AppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&webappv1alpha1.App{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Named("app").
		Complete(r)
}
