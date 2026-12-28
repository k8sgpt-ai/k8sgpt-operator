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
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/pkg/resources"
	"github.com/k8sgpt-ai/k8sgpt-operator/pkg/sinks"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// nextStepStub stands in for the step that runs after ResultStatusStep.
type nextStepStub struct{}

func (s *nextStepStub) execute(*K8sGPTInstance) (ctrl.Result, error) { return ctrl.Result{}, nil }
func (s *nextStepStub) setNext(K8sGPT)                               {}

// A Result that was sent to the sink and stays unchanged (historical) on the
// following analyses must not be sent again, whether the webhook URL is set in
// spec.sink.webhook or read from a Secret.
func TestResultStatusStepSendsUnchangedResultOnce(t *testing.T) {
	var posts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	tests := []struct {
		name string
		sink corev1alpha1.WebhookRef
	}{
		{
			name: "webhook in spec",
			sink: corev1alpha1.WebhookRef{Type: "slack", Endpoint: server.URL},
		},
		{
			name: "webhook in Secret",
			sink: corev1alpha1.WebhookRef{Type: "slack", Secret: &corev1alpha1.SecretRef{Name: "slack-webhook", Key: "url"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			posts.Store(0)
			ctx := context.Background()
			scheme := runtime.NewScheme()
			require.NoError(t, corev1alpha1.AddToScheme(scheme))
			require.NoError(t, corev1.AddToScheme(scheme))

			k8sgpt := &corev1alpha1.K8sGPT{
				ObjectMeta: metav1.ObjectMeta{Name: "k8sgpt-sample", Namespace: "default"},
				Spec: corev1alpha1.K8sGPTSpec{
					AI:   &corev1alpha1.AISpec{Backend: "openai"},
					Sink: &tt.sink,
				},
			}
			secret := &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "slack-webhook", Namespace: "default"},
				Data:       map[string][]byte{"url": []byte(server.URL)},
			}
			result := &corev1alpha1.Result{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pod-defaultweb",
					Namespace: "default",
					Labels: map[string]string{
						"k8sgpts.k8sgpt.ai/name":      k8sgpt.Name,
						"k8sgpts.k8sgpt.ai/namespace": k8sgpt.Namespace,
					},
				},
				Spec:   corev1alpha1.ResultSpec{Kind: "Pod", Name: "default/web"},
				Status: corev1alpha1.ResultStatus{LifeCycle: string(resources.CreatedResult)},
			}
			k8sClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(&corev1alpha1.Result{}).
				WithObjects(k8sgpt, secret, result).
				Build()

			instance := &K8sGPTInstance{
				R: &K8sGPTReconciler{
					Client:     k8sClient,
					SinkClient: sinks.NewClient(5 * time.Second),
				},
				req:          ctrl.Request{NamespacedName: client.ObjectKeyFromObject(k8sgpt)},
				Ctx:          ctx,
				K8sgptConfig: k8sgpt,
				logger:       ctrl.Log.WithName("test-result-status-step"),
			}
			step := &ResultStatusStep{}
			step.setNext(&nextStepStub{})

			// The new Result is sent once.
			_, err := step.execute(instance)
			require.NoError(t, err)
			require.EqualValues(t, 1, posts.Load())

			// The next analyses find the same problem: AnalysisStep marks the
			// Result historical, and it must not be sent again.
			for i := 0; i < 2; i++ {
				var res corev1alpha1.Result
				require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(result), &res))
				res.Status.LifeCycle = string(resources.NoOpResult)
				require.NoError(t, k8sClient.Status().Update(ctx, &res))

				_, err = step.execute(instance)
				require.NoError(t, err)
			}
			require.EqualValues(t, 1, posts.Load(), "an unchanged Result was sent again")

			var sent corev1alpha1.Result
			require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(result), &sent))
			require.NotEmpty(t, sent.Status.Webhook)
			if tt.sink.Secret != nil {
				require.NotContains(t, sent.Status.Webhook, server.URL, "the webhook URL from the Secret was written to the Result status")
			}
		})
	}
}
