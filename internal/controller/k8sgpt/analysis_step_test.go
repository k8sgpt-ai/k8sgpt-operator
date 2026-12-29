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
	"errors"
	"testing"

	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/pkg/integrations"
	metricspkg "github.com/k8sgpt-ai/k8sgpt-operator/pkg/metrics"
	"github.com/k8sgpt-ai/k8sgpt-operator/pkg/resources"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

var _ = Describe("AnalysisStep", func() {
	var step *AnalysisStep

	BeforeEach(func() {
		step = &AnalysisStep{
			logger: ctrl.Log.WithName("test-analysis-step"),
		}
	})

	Describe("getResultObjectNamespace", func() {
		Context("when the result has a namespace in the name", func() {
			It("should extract the namespace from the name", func() {
				result := corev1alpha1.ResultSpec{
					Name: "default/my-pod",
					Kind: "Pod",
				}
				Expect(step.getResultObjectNamespace(result)).To(Equal("default"))
			})
		})

		Context("when the result doesn't have a namespace in the name", func() {
			It("should return an empty string", func() {
				result := corev1alpha1.ResultSpec{
					Name: "my-cluster-scoped-resource",
					Kind: "Node",
				}
				Expect(step.getResultObjectNamespace(result)).To(Equal(""))
			})
		})
	})

	Describe("getResultsPerNamespace", func() {
		Context("when given a list of results with different namespaces", func() {
			It("should correctly count results per namespace", func() {
				results := []corev1alpha1.ResultSpec{
					{Name: "default/pod-1", Kind: "Pod"},
					{Name: "default/pod-2", Kind: "Pod"},
					{Name: "kube-system/pod-1", Kind: "Pod"},
					{Name: "cluster-resource", Kind: "Node"},
				}

				counts := step.getResultsPerNamespace(results)
				Expect(counts).To(HaveKeyWithValue("default", 2))
				Expect(counts).To(HaveKeyWithValue("kube-system", 1))
				Expect(counts).To(HaveKeyWithValue("", 1))
			})
		})
	})

	Describe("setk8sgptNumberOfResults", func() {
		// series returns the current gauge values keyed by "k8sgpt/object_namespace".
		series := func(gauge *prometheus.GaugeVec) map[string]float64 {
			ch := make(chan prometheus.Metric, 10)
			gauge.Collect(ch)
			close(ch)
			values := map[string]float64{}
			for m := range ch {
				var out dto.Metric
				Expect(m.Write(&out)).To(Succeed())
				labels := map[string]string{}
				for _, l := range out.GetLabel() {
					labels[l.GetName()] = l.GetValue()
				}
				values[labels["k8sgpt"]+"/"+labels["object_namespace"]] = out.GetGauge().GetValue()
			}
			return values
		}

		It("stops reporting namespaces that no longer have results", func() {
			metricsBuilder := metricspkg.NewMetricBuilder().AddMetric(metricspkg.MetricConfig{
				Name:   "k8sgpt_number_of_results",
				Labels: []string{"object_namespace", "k8sgpt"},
				Type:   metricspkg.Gauge,
			})
			gauge := metricsBuilder.GetGaugeVec("k8sgpt_number_of_results")
			newInstance := func(name string) *K8sGPTInstance {
				k8sgpt := &corev1alpha1.K8sGPT{}
				k8sgpt.Name = name
				return &K8sGPTInstance{
					R:            &K8sGPTReconciler{MetricsBuilder: metricsBuilder},
					K8sgptConfig: k8sgpt,
				}
			}
			instance := newInstance("test-k8sgpt")
			other := newInstance("other-k8sgpt")

			step.setk8sgptNumberOfResults(other, []corev1alpha1.ResultSpec{
				{Name: "default/pod-1", Kind: "Pod"},
			})
			step.setk8sgptNumberOfResults(instance, []corev1alpha1.ResultSpec{
				{Name: "default/pod-1", Kind: "Pod"},
				{Name: "kube-system/pod-1", Kind: "Pod"},
			})
			Expect(series(gauge)).To(Equal(map[string]float64{
				"other-k8sgpt/default":    1,
				"test-k8sgpt/default":     1,
				"test-k8sgpt/kube-system": 1,
			}))

			step.setk8sgptNumberOfResults(instance, []corev1alpha1.ResultSpec{
				{Name: "default/pod-1", Kind: "Pod"},
			})
			Expect(series(gauge)).To(Equal(map[string]float64{
				"other-k8sgpt/default": 1,
				"test-k8sgpt/default":  1,
			}))

			step.setk8sgptNumberOfResults(instance, nil)
			Expect(series(gauge)).To(Equal(map[string]float64{
				"other-k8sgpt/default": 1,
			}))
		})
	})

	Describe("analysis error status", func() {
		var (
			ctx            context.Context
			scheme         *runtime.Scheme
			k8sgpt         *corev1alpha1.K8sGPT
			namespacedName types.NamespacedName
		)

		BeforeEach(func() {
			ctx = context.Background()
			scheme = runtime.NewScheme()
			Expect(corev1alpha1.AddToScheme(scheme)).To(Succeed())
			k8sgpt = &corev1alpha1.K8sGPT{}
			k8sgpt.Name = "test-k8sgpt"
			k8sgpt.Namespace = "default"
			namespacedName = types.NamespacedName{Name: k8sgpt.Name, Namespace: k8sgpt.Namespace}
		})

		It("stores the latest Analyze error on status", func() {
			k8sClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(&corev1alpha1.K8sGPT{}).
				WithObjects(k8sgpt).
				Build()

			Expect(setAnalysisErrorStatus(ctx, k8sClient, k8sgpt, errors.New("failed while calling AI provider openai: unexpected EOF"))).To(Succeed())

			updated := &corev1alpha1.K8sGPT{}
			Expect(k8sClient.Get(ctx, namespacedName, updated)).To(Succeed())
			Expect(updated.Status.LastAnalysisError).To(ContainSubstring("unexpected EOF"))
			Expect(updated.Status.LastAnalysisErrorTime).NotTo(BeNil())
		})

		It("does not update status for an unchanged Analyze error", func() {
			const analysisError = "failed while calling AI provider openai: unexpected EOF"
			k8sgpt.Status.LastAnalysisError = analysisError
			originalTime := metav1.Now()
			k8sgpt.Status.LastAnalysisErrorTime = &originalTime
			statusUpdateCalls := 0
			k8sClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(&corev1alpha1.K8sGPT{}).
				WithObjects(k8sgpt).
				WithInterceptorFuncs(interceptor.Funcs{
					SubResourceUpdate: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
						statusUpdateCalls++
						return c.SubResource(subResourceName).Update(ctx, obj, opts...)
					},
				}).
				Build()

			step.recordAnalysisError(&K8sGPTInstance{
				R:            &K8sGPTReconciler{Client: k8sClient},
				Ctx:          ctx,
				K8sgptConfig: k8sgpt,
				logger:       ctrl.Log.WithName("test-analysis-error-status"),
			}, errors.New(analysisError))
			Expect(statusUpdateCalls).To(Equal(0))
			Expect(k8sgpt.Status.LastAnalysisErrorTime).To(Equal(&originalTime))
		})

		It("clears the stored Analyze error after recovery", func() {
			k8sgpt.Status.LastAnalysisError = "failed while calling AI provider openai: unexpected EOF"
			now := metav1.Now()
			k8sgpt.Status.LastAnalysisErrorTime = &now
			k8sClient := fake.NewClientBuilder().
				WithScheme(scheme).
				WithStatusSubresource(&corev1alpha1.K8sGPT{}).
				WithObjects(k8sgpt).
				Build()

			Expect(clearAnalysisErrorStatus(ctx, k8sClient, k8sgpt)).To(Succeed())

			updated := &corev1alpha1.K8sGPT{}
			Expect(k8sClient.Get(ctx, namespacedName, updated)).To(Succeed())
			Expect(updated.Status.LastAnalysisError).To(BeEmpty())
			Expect(updated.Status.LastAnalysisErrorTime).To(BeNil())
		})
	})
})

func TestProcessRawResultsCreatesOneResultForEveryFilterKind(t *testing.T) {
	ctx := context.Background()
	scheme := runtime.NewScheme()
	require.NoError(t, corev1alpha1.AddToScheme(scheme))

	config := &corev1alpha1.K8sGPT{
		ObjectMeta: metav1.ObjectMeta{Name: "k8sgpt", Namespace: "k8sgpt"},
		Spec: corev1alpha1.K8sGPTSpec{
			Filters: []string{"Pod", "Deployment", "StatefulSet", "DaemonSet", "Service", "Ingress"},
			AI:      &corev1alpha1.AISpec{Backend: "openai"},
		},
	}
	k8sClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(config).Build()
	metricsBuilder := metricspkg.NewMetricBuilder().AddMetric(metricspkg.MetricConfig{
		Name:   "k8sgpt_number_of_results_by_type",
		Labels: []string{"object_namespace", "kind", "name", "k8sgpt"},
		Type:   metricspkg.Gauge,
	})

	instance := &K8sGPTInstance{
		R: &K8sGPTReconciler{
			Client:         k8sClient,
			MetricsBuilder: metricsBuilder,
		},
		Ctx:          ctx,
		K8sgptConfig: config,
		logger:       ctrl.Log.WithName("test-process-raw-results"),
	}

	resultSpecs := make([]corev1alpha1.ResultSpec, 0, len(config.Spec.Filters))
	for _, kind := range config.Spec.Filters {
		resultSpecs = append(resultSpecs, corev1alpha1.ResultSpec{
			Kind:  kind,
			Name:  "shop/checkout",
			Error: []corev1alpha1.Failure{{Text: kind + " failure"}},
		})
	}

	rawResults, err := resources.MapResults(integrations.Integrations{}, resultSpecs, *config)
	require.NoError(t, err)
	require.Len(t, rawResults, len(resultSpecs))

	step := &AnalysisStep{logger: ctrl.Log.WithName("test-analysis-step")}
	require.NoError(t, step.processRawResults(rawResults, instance))

	var resultList corev1alpha1.ResultList
	require.NoError(t, k8sClient.List(ctx, &resultList, client.InNamespace(config.Namespace)))
	require.Len(t, resultList.Items, len(resultSpecs))

	var kinds []string
	for _, result := range resultList.Items {
		kinds = append(kinds, result.Spec.Kind)
	}
	require.ElementsMatch(t, config.Spec.Filters, kinds)
}

// Every K8sGPT rebuilds its own k8sgpt_number_of_results_by_type series on each
// analysis. The analysis of one K8sGPT must not drop the series of another.
func TestProcessRawResultsKeepsResultsByTypeOfOtherK8sGPTs(t *testing.T) {
	ctx := context.Background()
	scheme := runtime.NewScheme()
	require.NoError(t, corev1alpha1.AddToScheme(scheme))
	k8sClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	metricsBuilder := metricspkg.NewMetricBuilder().AddMetric(metricspkg.MetricConfig{
		Name:   "k8sgpt_number_of_results_by_type",
		Labels: []string{"object_namespace", "kind", "name", "k8sgpt"},
		Type:   metricspkg.Gauge,
	})
	gauge := metricsBuilder.GetGaugeVec("k8sgpt_number_of_results_by_type")
	step := &AnalysisStep{logger: ctrl.Log.WithName("test-analysis-step")}

	analyze := func(name string, results ...corev1alpha1.ResultSpec) {
		config := &corev1alpha1.K8sGPT{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: name},
			Spec:       corev1alpha1.K8sGPTSpec{AI: &corev1alpha1.AISpec{Backend: "openai"}},
		}
		rawResults, err := resources.MapResults(integrations.Integrations{}, results, *config)
		require.NoError(t, err)
		require.NoError(t, step.processRawResults(rawResults, &K8sGPTInstance{
			R:            &K8sGPTReconciler{Client: k8sClient, MetricsBuilder: metricsBuilder},
			Ctx:          ctx,
			K8sgptConfig: config,
			logger:       ctrl.Log.WithName("test-process-raw-results"),
		}))
	}

	// series returns the gauge values keyed by "k8sgpt kind name".
	series := func() map[string]float64 {
		ch := make(chan prometheus.Metric, 10)
		gauge.Collect(ch)
		close(ch)
		values := map[string]float64{}
		for m := range ch {
			var out dto.Metric
			require.NoError(t, m.Write(&out))
			labels := map[string]string{}
			for _, l := range out.GetLabel() {
				labels[l.GetName()] = l.GetValue()
			}
			values[labels["k8sgpt"]+" "+labels["kind"]+" "+labels["name"]] = out.GetGauge().GetValue()
		}
		return values
	}

	analyze("team-a", corev1alpha1.ResultSpec{Kind: "Pod", Name: "shop/checkout"})
	analyze("team-b", corev1alpha1.ResultSpec{Kind: "Service", Name: "billing/api"})
	require.Equal(t, map[string]float64{
		"team-a Pod shop/checkout":   1,
		"team-b Service billing/api": 1,
	}, series())

	// The next analysis of team-a finds nothing: only its own series goes away.
	analyze("team-a")
	require.Equal(t, map[string]float64{
		"team-b Service billing/api": 1,
	}, series())
}
