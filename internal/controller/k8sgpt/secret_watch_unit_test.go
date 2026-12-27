/*
Copyright 2024 The K8sGPT Authors.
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
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// The watch sees every Secret of the cluster, so it only keeps their metadata in memory.
func TestFindK8sGPTsForSecretNeedsOnlyMetadata(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1alpha1.AddToScheme(scheme))
	resource := func(namespace, name, secret string) *corev1alpha1.K8sGPT {
		k8sgpt := k8sgptResource(namespace, name)
		k8sgpt.Spec.AI = &corev1alpha1.AISpec{Secret: &corev1alpha1.SecretRef{Name: secret, Key: "key"}}
		return k8sgpt
	}
	r := &K8sGPTReconciler{Client: fake.NewClientBuilder().WithScheme(scheme).
		WithIndex(&corev1alpha1.K8sGPT{}, aiSecretIndexField, func(obj client.Object) []string {
			return []string{obj.(*corev1alpha1.K8sGPT).Spec.AI.Secret.Name}
		}).
		WithObjects(
			resource("team-a", "k8sgpt", "ai-key"),
			resource("team-a", "other-secret", "other-key"),
			resource("team-b", "other-namespace", "ai-key"),
		).Build()}

	requests := r.findK8sGPTsForSecret(context.Background(), &metav1.PartialObjectMetadata{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{Namespace: "team-a", Name: "ai-key"},
	})
	require.Equal(t, []reconcile.Request{{NamespacedName: types.NamespacedName{Namespace: "team-a", Name: "k8sgpt"}}}, requests)
}
