package controller

import (
	"context"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	bindv1alpha1 "github.com/IUCLabs/bind-operator/api/v1alpha1"
)

func TestTSIGAPIDeploymentUsesImageEntrypoint(t *testing.T) {
	api := &bindv1alpha1.BindTSIGAPI{ObjectMeta: metav1.ObjectMeta{Name: "tsig", Namespace: "dns"}}

	cases := map[string][]client.Object{
		"create": {api},
		"update clears stale command": {api, &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: "tsig", Namespace: "dns"},
			Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
				Containers: []corev1.Container{{Name: "tsig-api", Image: "x", Command: []string{"tsig-api"}}},
			}}},
		}},
	}
	for name, objs := range cases {
		t.Run(name, func(t *testing.T) {
			scheme := testScheme(t)
			cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()
			r := &BindTSIGAPIReconciler{Client: cl, Scheme: scheme}
			ctx := context.Background()

			var cur bindv1alpha1.BindTSIGAPI
			if err := cl.Get(ctx, types.NamespacedName{Namespace: "dns", Name: "tsig"}, &cur); err != nil {
				t.Fatal(err)
			}
			if err := r.reconcileDeployment(ctx, &cur, "tsig-token", "dns"); err != nil {
				t.Fatalf("reconcileDeployment: %v", err)
			}

			var dep appsv1.Deployment
			if err := cl.Get(ctx, types.NamespacedName{Namespace: "dns", Name: "tsig"}, &dep); err != nil {
				t.Fatal(err)
			}
			containers := dep.Spec.Template.Spec.Containers
			if len(containers) != 1 {
				t.Fatalf("containers = %d, want 1", len(containers))
			}
			c := containers[0]
			if len(c.Command) != 0 {
				t.Errorf("Command = %v, want empty so the ko image entrypoint runs", c.Command)
			}
			if len(c.Args) != 0 {
				t.Errorf("Args = %v, want empty (tsigapi is configured via env)", c.Args)
			}
			if c.Image != "ghcr.io/iuclabs/bind-tsig-api:latest" {
				t.Errorf("Image = %q, want default", c.Image)
			}
		})
	}
}
