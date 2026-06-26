package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	platformv1alpha1 "over-operator/api/v1alpha1"
	"over-operator/internal/workload"
)

func TestTenantReconcilerCreatesDeployment(t *testing.T) {
	ctx := context.Background()
	scheme := runtime.NewScheme()
	if err := platformv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := appsv1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	tenant := &platformv1alpha1.Tenant{}
	tenant.Name = "sample"
	tenant.Namespace = "default"
	tenant.Spec.TenantID = "tenant-123"

	client := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(tenant).
		Build()

	reconciler := &TenantReconciler{
		Client: client,
		Scheme: scheme,
	}

	if _, err := reconciler.Reconcile(ctx, ctrl.Request{
		NamespacedName: types.NamespacedName{Name: tenant.Name, Namespace: tenant.Namespace},
	}); err != nil {
		t.Fatal(err)
	}

	deployment := &appsv1.Deployment{}
	if err := client.Get(ctx, types.NamespacedName{Name: tenant.Name, Namespace: tenant.Namespace}, deployment); err != nil {
		t.Fatal(err)
	}
	if got := deployment.Spec.Template.Spec.Containers[0].Image; got != "nginx:alpine" {
		t.Fatalf("image = %q, want %q", got, "nginx:alpine")
	}
	if got := deployment.Labels[workload.TenantIDLabel]; got != tenant.Spec.TenantID {
		t.Fatalf("tenant ID label = %q, want %q", got, tenant.Spec.TenantID)
	}
	if len(deployment.OwnerReferences) != 1 || deployment.OwnerReferences[0].Name != tenant.Name {
		t.Fatalf("ownerReferences = %#v, want Tenant owner", deployment.OwnerReferences)
	}
}
