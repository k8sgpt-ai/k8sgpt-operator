/*
Copyright 2023 The K8sGPT Authors.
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

package k8sgpt

import (
	"context"
	"testing"

	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	metricspkg "github.com/k8sgpt-ai/k8sgpt-operator/pkg/metrics"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// Without spec.version the operator deploys the "latest" tag. PreAnalysisStep
// must treat that image as up to date and must never write an image with an
// empty tag, which fails to pull with InvalidImageName.
func TestPreAnalysisStepWithoutVersionKeepsLatestTag(t *testing.T) {
	tests := []struct {
		name         string
		runningImage string
	}{
		{name: "deployment runs latest", runningImage: "ghcr.io/k8sgpt-ai/k8sgpt:latest"},
		{name: "deployment runs another tag", runningImage: "ghcr.io/k8sgpt-ai/k8sgpt:v0.4.32"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			scheme := runtime.NewScheme()
			require.NoError(t, corev1alpha1.AddToScheme(scheme))
			require.NoError(t, appsv1.AddToScheme(scheme))
			require.NoError(t, corev1.AddToScheme(scheme))

			k8sgpt := &corev1alpha1.K8sGPT{
				ObjectMeta: metav1.ObjectMeta{Name: "k8sgpt-sample", Namespace: "default"},
				Spec: corev1alpha1.K8sGPTSpec{
					Repository: "ghcr.io/k8sgpt-ai/k8sgpt",
					AI:         &corev1alpha1.AISpec{Backend: "openai"},
				},
			}
			deployment := &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{Name: k8sgpt.Name, Namespace: k8sgpt.Namespace},
				Spec: appsv1.DeploymentSpec{
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{{Name: "k8sgpt", Image: tt.runningImage}},
						},
					},
				},
			}
			k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(k8sgpt, deployment).Build()

			var running appsv1.Deployment
			require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(deployment), &running))
			instance := &K8sGPTInstance{
				R:                &K8sGPTReconciler{Client: k8sClient, MetricsBuilder: metricspkg.NewMetricBuilder()},
				Ctx:              ctx,
				K8sgptConfig:     k8sgpt,
				k8sgptDeployment: &running,
				hasReadyReplicas: true,
				logger:           ctrl.Log.WithName("test-pre-analysis-step"),
			}

			// The fake client has no K8sGPT Service, so an up-to-date run ends at
			// the address lookup with an error. Only the image matters here.
			_, _ = (&PreAnalysisStep{}).execute(instance)

			var got appsv1.Deployment
			require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(deployment), &got))
			require.Equal(t, "ghcr.io/k8sgpt-ai/k8sgpt:latest", got.Spec.Template.Spec.Containers[0].Image)
		})
	}
}
