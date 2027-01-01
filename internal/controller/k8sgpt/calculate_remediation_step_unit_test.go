package k8sgpt

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-logr/logr"
	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/conversions"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestMutationNameIsStableAndBounded(t *testing.T) {
	ref := corev1.ObjectReference{APIVersion: "apps/v1", Kind: "Deployment", Namespace: "shop", Name: strings.Repeat("a", 80), UID: "u1"}
	name := mutationName("k8sgpt", ref)
	if len(name) > 63 || name != mutationName("k8sgpt", ref) {
		t.Fatalf("name = %q, want a stable name of at most 63 characters", name)
	}
	recreated := ref
	recreated.UID = "u2"
	if name == mutationName("k8sgpt", recreated) || name == mutationName("other", ref) {
		t.Fatal("different targets or owners share a name")
	}
}

type remediationFixture struct {
	t       *testing.T
	client  client.Client
	scheme  *runtime.Scheme
	config  *corev1alpha1.K8sGPT
	results *corev1alpha1.ResultList
}

// newRemediationFixture has a Deployment with three failing pods, and findings
// for each pod and the Deployment itself.
func newRemediationFixture(t *testing.T, reason string) *remediationFixture {
	t.Helper()
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := corev1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	yes := true
	owned := func(name string, uid types.UID, kind, owner string, ownerUID types.UID) metav1.ObjectMeta {
		m := metav1.ObjectMeta{Name: name, Namespace: "shop", UID: uid}
		if kind != "" {
			m.OwnerReferences = []metav1.OwnerReference{{APIVersion: "apps/v1", Kind: kind, Name: owner, UID: ownerUID, Controller: &yes}}
		}
		return m
	}
	template := corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "app:bad"}}}}
	f := &remediationFixture{t: t, scheme: scheme, results: &corev1alpha1.ResultList{}}
	f.config = &corev1alpha1.K8sGPT{ObjectMeta: metav1.ObjectMeta{Name: "k", Namespace: "ops", UID: "config"}, Spec: corev1alpha1.K8sGPTSpec{
		AI: &corev1alpha1.AISpec{AutoRemediation: corev1alpha1.AutoRemediation{Enabled: true, Resources: []string{"Pod", "ReplicaSet", "Deployment"}}}}}
	objects := []client.Object{f.config,
		&appsv1.Deployment{ObjectMeta: owned("web", "dep", "", "", ""), Spec: appsv1.DeploymentSpec{Template: template}},
		&appsv1.ReplicaSet{ObjectMeta: owned("web-1", "rs", "Deployment", "web", "dep"), Spec: appsv1.ReplicaSetSpec{Template: template}},
	}
	f.addResult("Deployment", "shop/web")
	for i := range 3 {
		name := fmt.Sprintf("web-1-%d", i)
		objects = append(objects, &corev1.Pod{ObjectMeta: owned(name, types.UID(name), "ReplicaSet", "web-1", "rs"), Spec: template.Spec,
			Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{{Name: "app", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: reason}}}}}})
		f.addResult("Pod", "shop/"+name)
	}
	f.client = fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).WithStatusSubresource(&corev1alpha1.Mutation{}).Build()
	return f
}

func (f *remediationFixture) addResult(kind, name string) {
	id := fmt.Sprintf("r%d", len(f.results.Items))
	f.results.Items = append(f.results.Items, corev1alpha1.Result{
		TypeMeta:   metav1.TypeMeta{APIVersion: corev1alpha1.GroupVersion.String(), Kind: "Result"},
		ObjectMeta: metav1.ObjectMeta{Name: id, Namespace: "ops", UID: types.UID(id)}, Spec: corev1alpha1.ResultSpec{Kind: kind, Name: name}})
}

// analyze does what the remediation step does after an analysis.
func (f *remediationFixture) analyze() []corev1alpha1.Mutation {
	f.t.Helper()
	ctx := context.Background()
	for _, resource := range conversions.ResultsToEligibleResources(ctx, f.config, f.client, f.scheme, logr.Discard(), f.results) {
		if err := ensureMutation(ctx, f.client, f.client, f.config, resource, logr.Discard()); err != nil {
			f.t.Fatal(err)
		}
	}
	list := &corev1alpha1.MutationList{}
	if err := f.client.List(ctx, list); err != nil {
		f.t.Fatal(err)
	}
	return list.Items
}

func TestOneMutationPerTarget(t *testing.T) {
	f := newRemediationFixture(t, "ImagePullBackOff")
	f.analyze()
	mutations := f.analyze()
	if len(mutations) != 1 {
		t.Fatalf("mutations = %d, want 1", len(mutations))
	}
	m := mutations[0]
	if ref := m.Spec.ResourceRef; ref.Kind != "Deployment" || ref.UID != "dep" {
		t.Fatalf("target = %+v, want the Deployment", ref)
	}
	if !metav1.IsControlledBy(&m, f.config) || m.OwnerReferences[0].Kind != "K8sGPT" || len(m.Finalizers) != 0 {
		t.Fatalf("metadata = %+v", m.ObjectMeta)
	}
}

func TestOtherFailuresCreateNoMutation(t *testing.T) {
	if got := newRemediationFixture(t, "CrashLoopBackOff").analyze(); len(got) != 0 {
		t.Fatalf("mutations = %d, want 0", len(got))
	}
}

func TestFinishedMutationRestartsOnlyForANewFailure(t *testing.T) {
	past := metav1.NewTime(time.Now().Add(-time.Hour))
	now := metav1.Now()
	for _, tc := range []struct {
		name    string
		status  corev1alpha1.MutationStatus
		restart bool
	}{
		{"failed for this image", corev1alpha1.MutationStatus{Phase: corev1alpha1.AutoRemediationPhaseFailed, Container: "app", CurrentImage: "app:bad"}, false},
		{"failed for another image", corev1alpha1.MutationStatus{Phase: corev1alpha1.AutoRemediationPhaseFailed, Container: "app", CurrentImage: "app:worse"}, true},
		{"declined for this image", corev1alpha1.MutationStatus{Phase: corev1alpha1.AutoRemediationAborted, Container: "app", CurrentImage: "app:bad"}, false},
		{"fixed a moment ago", corev1alpha1.MutationStatus{Phase: corev1alpha1.AutoRemediationPhaseSuccessful, AppliedAt: &now}, false},
		{"fixed long ago", corev1alpha1.MutationStatus{Phase: corev1alpha1.AutoRemediationPhaseSuccessful, AppliedAt: &past}, true},
		{"still verifying", corev1alpha1.MutationStatus{Phase: corev1alpha1.AutoRemediationPending, CurrentImage: "app:other"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRemediationFixture(t, "ErrImagePull")
			m := f.analyze()[0]
			m.Spec.ApprovedPatchHash = "old"
			if err := f.client.Update(context.Background(), &m); err != nil {
				t.Fatal(err)
			}
			m.Status = tc.status
			if err := f.client.Status().Update(context.Background(), &m); err != nil {
				t.Fatal(err)
			}
			m = f.analyze()[0]
			if got := m.Status.Phase == corev1alpha1.AutoRemediationPhaseNotStarted; got != tc.restart {
				t.Fatalf("restarted = %v, want %v", got, tc.restart)
			}
			if tc.restart && m.Spec.ApprovedPatchHash != "" {
				t.Fatal("the old approval survived the restart")
			}
		})
	}
}
