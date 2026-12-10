package controller

import (
	"context"
	"errors"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	identityv1alpha1 "example.com/auth-broker/api/v1alpha1"
	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider/inmemory"
)

var _ = Describe("IdentityProvider & AuthClient Controllers", func() {
	const ns = "default"
	var mem *inmemory.Provider
	var builder *DefaultProviderBuilder

	BeforeEach(func() {
		mem = inmemory.New()
		builder = &DefaultProviderBuilder{InMemory: mem}
	})

	It("reconciles IdentityProvider, OIDC AuthClient, Secret, drift repair, and finalizer cleanup", func() {
		idp := &identityv1alpha1.IdentityProvider{
			ObjectMeta: metav1.ObjectMeta{Name: "mem-idp", Namespace: ns},
			Spec:       identityv1alpha1.IdentityProviderSpec{Type: "inmemory"},
		}
		Expect(k8sClient.Create(ctx, idp)).To(Succeed())
		DeferCleanup(func() {
			_ = k8sClient.Delete(ctx, idp)
		})

		idpRec := &IdentityProviderReconciler{
			Client:          k8sClient,
			Scheme:          k8sClient.Scheme(),
			ProviderBuilder: builder,
		}
		_, err := idpRec.Reconcile(ctx, reconcile.Request{NamespacedName: types.NamespacedName{Name: idp.Name, Namespace: ns}})
		Expect(err).NotTo(HaveOccurred())

		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: idp.Name, Namespace: ns}, idp)).To(Succeed())
		Expect(meta.IsStatusConditionTrue(idp.Status.Conditions, "Ready")).To(BeTrue())

		ac := &identityv1alpha1.AuthClient{
			ObjectMeta: metav1.ObjectMeta{Name: "web-oidc", Namespace: ns},
			Spec: identityv1alpha1.AuthClientSpec{
				ProviderRef:      "mem-idp",
				Protocol:         "oidc",
				OutputSecretName: "web-oidc-creds",
				SyncInterval:     "5s",
				OIDC: &identityv1alpha1.OIDCClientSpec{
					RedirectURIs: []string{"http://localhost:3000/callback"},
					GrantTypes:   []string{"authorization_code"},
					Scopes:       []string{"openid", "profile"},
				},
			},
		}
		Expect(k8sClient.Create(ctx, ac)).To(Succeed())

		acRec := &AuthClientReconciler{
			Client:          k8sClient,
			Scheme:          k8sClient.Scheme(),
			ProviderBuilder: builder,
		}
		req := reconcile.Request{NamespacedName: types.NamespacedName{Name: ac.Name, Namespace: ns}}

		// First reconcile adds finalizer; second creates upstream client and output Secret.
		_, err = acRec.Reconcile(ctx, req)
		Expect(err).NotTo(HaveOccurred())
		_, err = acRec.Reconcile(ctx, req)
		Expect(err).NotTo(HaveOccurred())

		Expect(k8sClient.Get(ctx, req.NamespacedName, ac)).To(Succeed())
		Expect(ac.Status.ClientID).To(Equal("web-oidc"))
		Expect(meta.IsStatusConditionTrue(ac.Status.Conditions, "Ready")).To(BeTrue())

		sec := &corev1.Secret{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "web-oidc-creds", Namespace: ns}, sec)).To(Succeed())
		Expect(string(sec.Data["client_id"])).To(Equal("web-oidc"))
		Expect(string(sec.Data["client_secret"])).NotTo(BeEmpty())

		// Simulate manual drift directly in the upstream provider.
		_, err = mem.UpdateClient(ctx, "web-oidc", broker.ClientSpec{
			Name:     "web-oidc",
			Protocol: broker.ProtocolOIDC,
			OIDC: &broker.OIDCConfig{
				RedirectURIs: []string{"http://tampered.local/cb"},
				GrantTypes:   []string{"authorization_code"},
				Scopes:       []string{"openid"},
			},
		})
		Expect(err).NotTo(HaveOccurred())

		_, err = acRec.Reconcile(ctx, req)
		Expect(err).NotTo(HaveOccurred())
		healed, err := mem.GetClient(ctx, "web-oidc")
		Expect(err).NotTo(HaveOccurred())
		Expect(healed.Spec.OIDC.RedirectURIs).To(Equal([]string{"http://localhost:3000/callback"}))

		// Delete CR and verify finalizer deletes upstream client.
		Expect(k8sClient.Delete(ctx, ac)).To(Succeed())
		Eventually(func(g Gomega) {
			_, rErr := acRec.Reconcile(ctx, req)
			g.Expect(rErr).NotTo(HaveOccurred())
			err := k8sClient.Get(ctx, req.NamespacedName, &identityv1alpha1.AuthClient{})
			g.Expect(apierrors.IsNotFound(err)).To(BeTrue())
		}, 5*time.Second, 100*time.Millisecond).Should(Succeed())

		_, err = mem.GetClient(context.Background(), "web-oidc")
		Expect(errors.Is(err, broker.ErrNotFound)).To(BeTrue())
	})
})
