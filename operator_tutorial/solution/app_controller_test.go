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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	webappv1alpha1 "example.com/app-operator/api/v1alpha1"
)

var _ = Describe("App Controller", func() {
	const appName = "test-app"
	const appNamespace = "default"

	nn := types.NamespacedName{
		Name:      appName,
		Namespace: appNamespace,
	}

	AfterEach(func() {
		app := &webappv1alpha1.App{}
		err := k8sClient.Get(ctx, nn, app)
		if err == nil {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, app))).To(Succeed())
		}
	})

	It("should create and update the owned Deployment and Service and update status", func() {
		replicas := int32(2)
		app := &webappv1alpha1.App{
			ObjectMeta: metav1.ObjectMeta{
				Name:      appName,
				Namespace: appNamespace,
			},
			Spec: webappv1alpha1.AppSpec{
				Image:    "nginx:1.27",
				Replicas: &replicas,
				Port:     8080,
			},
		}
		Expect(k8sClient.Create(ctx, app)).To(Succeed())

		reconciler := &AppReconciler{
			Client: k8sClient,
			Scheme: k8sClient.Scheme(),
		}

		By("reconciling the newly created App")
		_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: nn})
		Expect(err).NotTo(HaveOccurred())

		dep := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, nn, dep)).To(Succeed())
		Expect(dep.Spec.Replicas).NotTo(BeNil())
		Expect(*dep.Spec.Replicas).To(Equal(int32(2)))
		Expect(dep.Spec.Template.Spec.Containers).To(HaveLen(1))
		Expect(dep.Spec.Template.Spec.Containers[0].Image).To(Equal("nginx:1.27"))
		Expect(dep.Spec.Template.Spec.Containers[0].Ports[0].ContainerPort).To(Equal(int32(8080)))

		ownerRef := metav1.GetControllerOf(dep)
		Expect(ownerRef).NotTo(BeNil())
		Expect(ownerRef.Kind).To(Equal("App"))
		Expect(ownerRef.Name).To(Equal(appName))

		svc := &corev1.Service{}
		Expect(k8sClient.Get(ctx, nn, svc)).To(Succeed())
		Expect(svc.Spec.Ports).To(HaveLen(1))
		Expect(svc.Spec.Ports[0].Port).To(Equal(int32(8080)))

		fetchedApp := &webappv1alpha1.App{}
		Expect(k8sClient.Get(ctx, nn, fetchedApp)).To(Succeed())
		availCond := meta.FindStatusCondition(fetchedApp.Status.Conditions, "Available")
		Expect(availCond).NotTo(BeNil())
		// envtest runs only kube-apiserver + etcd (no kubelet), so pods never become ready.
		Expect(availCond.Status).To(Equal(metav1.ConditionFalse))
		Expect(availCond.Reason).To(Equal("Progressing"))

		By("updating the App spec and reconciling again")
		newReplicas := int32(4)
		fetchedApp.Spec.Replicas = &newReplicas
		fetchedApp.Spec.Image = "nginx:1.27-alpine"
		Expect(k8sClient.Update(ctx, fetchedApp)).To(Succeed())

		_, err = reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: nn})
		Expect(err).NotTo(HaveOccurred())

		Expect(k8sClient.Get(ctx, nn, dep)).To(Succeed())
		Expect(*dep.Spec.Replicas).To(Equal(int32(4)))
		Expect(dep.Spec.Template.Spec.Containers[0].Image).To(Equal("nginx:1.27-alpine"))
	})

	It("should ignore a non-existent App without error", func() {
		reconciler := &AppReconciler{
			Client: k8sClient,
			Scheme: k8sClient.Scheme(),
		}
		missing := types.NamespacedName{
			Name:      "does-not-exist",
			Namespace: appNamespace,
		}
		_, err := reconciler.Reconcile(context.Background(), reconcile.Request{NamespacedName: missing})
		Expect(err).NotTo(HaveOccurred())
	})
})
