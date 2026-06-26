package workload

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"

	platformv1alpha1 "over-operator/api/v1alpha1"
)

const (
	DeploymentImage = "nginx:alpine"
	TenantIDLabel   = "platform.overthinker.io/tenant-id"
)

func ApplyDeployment(deployment *appsv1.Deployment, tenant *platformv1alpha1.Tenant, scheme *runtime.Scheme) error {
	labels := map[string]string{
		"app.kubernetes.io/name":       "tenant-workload",
		"app.kubernetes.io/managed-by": "operator",
		TenantIDLabel:                  tenant.Spec.TenantID,
	}
	replicas := int32(1)

	deployment.Labels = labels
	deployment.Spec = appsv1.DeploymentSpec{
		Replicas: &replicas,
		Selector: &metav1.LabelSelector{
			MatchLabels: labels,
		},
		Template: corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{
				Labels: labels,
			},
			Spec: corev1.PodSpec{
				Containers: []corev1.Container{
					{
						Name:  "app",
						Image: DeploymentImage,
					},
				},
			},
		},
	}

	return ctrl.SetControllerReference(tenant, deployment, scheme)
}
