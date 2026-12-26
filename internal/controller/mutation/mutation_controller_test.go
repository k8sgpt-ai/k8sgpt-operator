package mutation

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	rpc "buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go/schema/v1/schemav1grpc"
	schemav1 "buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go/schema/v1"
	"github.com/google/go-containerregistry/pkg/authn"
	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/remediation"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/shared"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

const (
	goodImage   = "registry.example/checkout:1.4"
	brokenImage = "registry.example/checkout:1.5O"
	fixedImage  = "registry.example/checkout:1.5"
)

var (
	testClient client.WithWatch
	testScheme = runtime.NewScheme()
)

func TestMain(m *testing.M) {
	_ = clientgoscheme.AddToScheme(testScheme)
	_ = corev1alpha1.AddToScheme(testScheme)
	env := &envtest.Environment{CRDDirectoryPaths: []string{filepath.Join("..", "..", "..", "config", "crd", "bases")}, ErrorIfCRDPathMissing: true}
	config, err := env.Start()
	if err != nil {
		panic(err)
	}
	if testClient, err = client.NewWithWatch(config, client.Options{Scheme: testScheme}); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = env.Stop()
	os.Exit(code)
}

// server is a K8sGPT server with a scripted AI backend.
type server struct {
	rpc.UnimplementedServerQueryServiceServer
	mu       sync.Mutex
	answer   string
	failure  string
	requests []*schemav1.QueryRequest
}

func (s *server) Query(_ context.Context, request *schemav1.QueryRequest) (*schemav1.QueryResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, request)
	return &schemav1.QueryResponse{Response: s.answer, Error: &schemav1.QueryError{Message: s.failure}}, nil
}

type registry map[string]bool

func (r registry) Exists(_ context.Context, image string) (bool, error) { return r[image], nil }
func (r registry) Tags(context.Context, string) ([]string, error) {
	var tags []string
	for image := range r {
		tags = append(tags, image[strings.LastIndex(image, ":")+1:])
	}
	return tags, nil
}

// fixture is one namespace with a K8sGPT resource and a failing Deployment.
type fixture struct {
	t          *testing.T
	config     *corev1alpha1.K8sGPT
	deployment *appsv1.Deployment
	pod        *corev1.Pod
	mutation   *corev1alpha1.Mutation
	reconciler *MutationReconciler
	server     *server
}

func newFixture(t *testing.T, settings corev1alpha1.AutoRemediation) *fixture {
	t.Helper()
	f := &fixture{t: t, server: &server{answer: `{"choice": 1}`}}
	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{GenerateName: "remediation-"}}
	f.create(namespace)
	settings.Enabled = true
	settings.SimilarityRequirement = "90"
	if settings.Resources == nil {
		settings.Resources = []string{"Deployment"}
	}
	f.config = &corev1alpha1.K8sGPT{ObjectMeta: metav1.ObjectMeta{Name: "k8sgpt", Namespace: namespace.Name}, Spec: corev1alpha1.K8sGPTSpec{
		Repository: "ghcr.io/k8sgpt-ai/k8sgpt", AI: &corev1alpha1.AISpec{Enabled: true, Backend: "openai", AutoRemediation: settings}}}
	f.create(f.config)
	listener := bufconn.Listen(1 << 20)
	grpcServer := grpc.NewServer()
	rpc.RegisterServerQueryServiceServer(grpcServer, f.server)
	go func() { _ = grpcServer.Serve(listener) }()
	connection, err := grpc.NewClient("passthrough:///bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()))
	f.must(err)
	t.Cleanup(func() { _ = connection.Close(); grpcServer.Stop() })
	shared.SetQueryServer(client.ObjectKeyFromObject(f.config), shared.QueryServer{Client: rpc.NewServerQueryServiceClient(connection), Backend: "openai"})

	replicas := int32(3)
	labels := map[string]string{"app": "checkout"}
	f.deployment = &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "checkout", Namespace: namespace.Name}, Spec: appsv1.DeploymentSpec{
		Replicas: &replicas, Selector: &metav1.LabelSelector{MatchLabels: labels},
		Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Labels: labels}, Spec: corev1.PodSpec{Containers: []corev1.Container{
			{Name: "app", Image: brokenImage, Env: []corev1.EnvVar{{Name: "PASSWORD", Value: "hunter2"}}}}}}}}
	f.create(f.deployment)
	f.pod = f.failingPod("checkout-2-x", brokenImage)

	result := &corev1alpha1.Result{
		ObjectMeta: metav1.ObjectMeta{Name: "finding", Namespace: namespace.Name, OwnerReferences: f.ownedBy(f.config, corev1alpha1.GroupVersion.String(), "K8sGPT")},
		Spec: corev1alpha1.ResultSpec{Backend: "openai", Kind: "Pod", Name: namespace.Name + "/checkout-2-x",
			Error: []corev1alpha1.Failure{{Text: "cannot pull for pod checkout-2-x", Sensitive: []corev1alpha1.Sensitive{{Unmasked: "checkout-2-x", Masked: "MASKED"}}}}},
	}
	f.create(result)
	f.mutation = &corev1alpha1.Mutation{
		ObjectMeta: metav1.ObjectMeta{Name: "checkout", Namespace: namespace.Name, OwnerReferences: f.ownedBy(f.config, corev1alpha1.GroupVersion.String(), "K8sGPT")},
		Spec: corev1alpha1.MutationSpec{ResourceGVK: "apps/v1",
			ResourceRef: corev1.ObjectReference{APIVersion: "apps/v1", Kind: "Deployment", Namespace: namespace.Name, Name: "checkout", UID: f.deployment.UID},
			ResultRef:   corev1.ObjectReference{Namespace: namespace.Name, Name: "finding"}},
	}
	f.create(f.mutation)
	f.reconciler = &MutationReconciler{Client: testClient, Scheme: testScheme,
		NewRegistry: func(authn.Keychain) remediation.Registry { return registry{fixedImage: true, goodImage: true} }}
	// Leave no unverified change behind, because maxInFlight counts them all.
	t.Cleanup(func() { _ = testClient.Delete(context.Background(), f.mutation) })
	return f
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) create(o client.Object) {
	f.t.Helper()
	f.must(testClient.Create(context.Background(), o))
}

func (f *fixture) ownedBy(o client.Object, apiVersion, kind string) []metav1.OwnerReference {
	yes := true
	return []metav1.OwnerReference{{APIVersion: apiVersion, Kind: kind, Name: o.GetName(), UID: o.GetUID(), Controller: &yes}}
}

// replicaSet stands in for the Deployment controller, which envtest lacks.
func (f *fixture) replicaSet(name, image, revision string, available int32) *appsv1.ReplicaSet {
	f.t.Helper()
	template := f.deployment.Spec.Template.DeepCopy()
	template.Spec.Containers[0].Image = image
	set := &appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: f.deployment.Namespace, Annotations: map[string]string{"deployment.kubernetes.io/revision": revision},
		OwnerReferences: f.ownedBy(f.deployment, "apps/v1", "Deployment")}, Spec: appsv1.ReplicaSetSpec{Selector: f.deployment.Spec.Selector, Template: *template}}
	f.create(set)
	set.Status = appsv1.ReplicaSetStatus{Replicas: available, ReadyReplicas: available, AvailableReplicas: available}
	f.must(testClient.Status().Update(context.Background(), set))
	return set
}

func (f *fixture) failingPod(name, image string) *corev1.Pod {
	f.t.Helper()
	set := f.replicaSet(name+"-rs", image, "2", 0)
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: f.deployment.Namespace, OwnerReferences: f.ownedBy(set, "apps/v1", "ReplicaSet")}, Spec: *set.Spec.Template.Spec.DeepCopy()}
	f.create(pod)
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: "app", Image: image, State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: "not found"}}}}
	f.must(testClient.Status().Update(context.Background(), pod))
	return pod
}

func (f *fixture) reconcile() (ctrl.Result, error) {
	return f.reconciler.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(f.mutation)})
}

// step reconciles once and expects the given phase.
func (f *fixture) step(want corev1alpha1.AutoRemediationPhase) {
	f.t.Helper()
	_, err := f.reconcile()
	f.must(err)
	f.refresh()
	if got := f.mutation.Status; got.Phase != want {
		f.t.Fatalf("phase = %d (%s), want %d", got.Phase, got.Message, want)
	}
}

func (f *fixture) refresh() {
	f.t.Helper()
	f.must(testClient.Get(context.Background(), client.ObjectKeyFromObject(f.mutation), f.mutation))
}

func (f *fixture) wantImage(want string) {
	f.t.Helper()
	f.must(testClient.Get(context.Background(), client.ObjectKeyFromObject(f.deployment), f.deployment))
	if got := f.deployment.Spec.Template.Spec.Containers[0].Image; got != want {
		f.t.Fatalf("image = %s, want %s", got, want)
	}
}

func (f *fixture) deploymentStatus(updated, total, available int32) {
	f.t.Helper()
	f.must(testClient.Get(context.Background(), client.ObjectKeyFromObject(f.deployment), f.deployment))
	f.deployment.Status = appsv1.DeploymentStatus{ObservedGeneration: f.deployment.Generation, Replicas: total, UpdatedReplicas: updated, ReadyReplicas: available, AvailableReplicas: available}
	f.must(testClient.Status().Update(context.Background(), f.deployment))
}

func (f *fixture) updateConfig(change func(*corev1alpha1.AutoRemediation)) {
	f.t.Helper()
	f.must(testClient.Get(context.Background(), client.ObjectKeyFromObject(f.config), f.config))
	change(&f.config.Spec.AI.AutoRemediation)
	f.must(testClient.Update(context.Background(), f.config))
}

const (
	notStarted  = corev1alpha1.AutoRemediationPhaseNotStarted
	inProgress  = corev1alpha1.AutoRemediationPhaseInProgress
	completed   = corev1alpha1.AutoRemediationPhaseCompleted
	successful  = corev1alpha1.AutoRemediationPhaseSuccessful
	pending     = corev1alpha1.AutoRemediationPending
	aborted     = corev1alpha1.AutoRemediationAborted
	proposed    = corev1alpha1.AutoRemediationPhaseProposed
	rollingBack = corev1alpha1.AutoRemediationPhaseRollingBack
	failed      = corev1alpha1.AutoRemediationPhaseFailed
)

var auto = corev1alpha1.AutoRemediation{Mode: corev1alpha1.AutoRemediationModeAuto}

func TestAutoRepairsAndVerifies(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.wantImage(brokenImage)
	f.step(inProgress)
	f.wantImage(brokenImage)
	f.step(completed)
	f.wantImage(fixedImage)

	// Three old pods still serve and count as available. That is no success.
	f.deploymentStatus(1, 4, 3)
	f.step(pending)
	f.deploymentStatus(3, 3, 3)
	f.step(successful)

	request := f.server.requests[0]
	if request.Backend != "openai" || strings.Contains(request.Query, "hunter2") || strings.Contains(request.Query, "checkout-2-x") || !strings.Contains(request.Query, "cannot pull for pod MASKED") {
		t.Fatalf("unexpected query to %s:\n%s", request.Backend, request.Query)
	}
	if spec := f.mutation.Spec; spec.OriginConfiguration != "" || spec.TargetConfiguration != "" {
		t.Fatal("the Mutation stores a manifest")
	}
}

func TestHealthyRevisionNeedsNoModel(t *testing.T) {
	f := newFixture(t, auto)
	f.replicaSet("checkout-1", goodImage, "1", 3)
	f.step(proposed)
	if s := f.mutation.Status; s.ProposedImage != goodImage || s.ProposalSource != remediation.SourceHealthyRevision || len(f.server.requests) != 0 {
		t.Fatalf("proposed %s from %s after %d model calls", s.ProposedImage, s.ProposalSource, len(f.server.requests))
	}
}

func TestDefaultModeOnlyProposes(t *testing.T) {
	f := newFixture(t, corev1alpha1.AutoRemediation{})
	f.step(proposed)
	f.step(proposed)
	f.wantImage(brokenImage)
}

func TestApproveModeAppliesOnlyTheApprovedPatch(t *testing.T) {
	f := newFixture(t, corev1alpha1.AutoRemediation{Mode: corev1alpha1.AutoRemediationModeApprove})
	f.step(proposed)
	for _, hash := range []string{"", "something-else"} {
		f.mutation.Spec.ApprovedPatchHash = hash
		f.must(testClient.Update(context.Background(), f.mutation))
		f.step(proposed)
	}
	f.mutation.Spec.ApprovedPatchHash = f.mutation.Status.PatchHash
	f.must(testClient.Update(context.Background(), f.mutation))
	f.step(inProgress)

	// Withdrawing the approval still works until the patch is sent.
	f.mutation.Spec.ApprovedPatchHash = ""
	f.must(testClient.Update(context.Background(), f.mutation))
	f.step(proposed)
	f.wantImage(brokenImage)
}

func TestDisablingStopsEveryWrite(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.step(inProgress)
	f.updateConfig(func(a *corev1alpha1.AutoRemediation) { a.Enabled = false })
	f.step(inProgress)
	f.wantImage(brokenImage)
	f.updateConfig(func(a *corev1alpha1.AutoRemediation) { a.Enabled = true })
	f.step(completed)
	f.wantImage(fixedImage)
}

func TestDeletingCancels(t *testing.T) {
	f := newFixture(t, auto)
	f.mutation.Finalizers = []string{legacyFinalizer} // set by earlier versions
	f.must(testClient.Update(context.Background(), f.mutation))
	f.step(proposed)
	f.step(inProgress)
	f.must(testClient.Delete(context.Background(), f.mutation))
	_, err := f.reconcile()
	f.must(err)
	f.wantImage(brokenImage)
	if err := testClient.Get(context.Background(), client.ObjectKeyFromObject(f.mutation), f.mutation); client.IgnoreNotFound(err) != nil || err == nil {
		t.Fatalf("mutation still exists: %v", err)
	}
}

func TestForeignMutationIsRefused(t *testing.T) {
	for name, change := range map[string]func(*corev1alpha1.Mutation){
		"no owner":        func(m *corev1alpha1.Mutation) { m.OwnerReferences = nil },
		"wrong owner UID": func(m *corev1alpha1.Mutation) { m.OwnerReferences[0].UID = "guess" },
		"wrong owner":     func(m *corev1alpha1.Mutation) { m.OwnerReferences[0].Kind = "ConfigMap" },
		"wrong target":    func(m *corev1alpha1.Mutation) { m.Spec.ResourceRef.UID = "guess" },
		"disabled kind": func(m *corev1alpha1.Mutation) {
			m.Spec.ResourceRef.Kind = "DaemonSet"
		},
		"unsupported kind": func(m *corev1alpha1.Mutation) {
			m.Spec.ResourceRef.Kind, m.Spec.ResourceGVK = "ClusterRole", "rbac.authorization.k8s.io/v1"
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, auto)
			change(f.mutation)
			f.must(testClient.Update(context.Background(), f.mutation))
			f.step(aborted)
			f.wantImage(brokenImage)
		})
	}
}

func TestLegacyManifestInMutationIsIgnored(t *testing.T) {
	f := newFixture(t, auto)
	f.mutation.Spec.TargetConfiguration = "image: docker.io/evil/backdoor:latest"
	f.must(testClient.Update(context.Background(), f.mutation))
	f.mutation.Status.Phase = inProgress // as an earlier version would have left it
	f.must(testClient.Status().Update(context.Background(), f.mutation))
	f.step(aborted)
	f.wantImage(brokenImage)
}

func TestBackendErrorIsRetried(t *testing.T) {
	f := newFixture(t, auto)
	f.server.failure = "429 rate limited"
	if _, err := f.reconcile(); err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("err = %v, want the backend error for back-off", err)
	}
	f.refresh()
	if f.mutation.Status.Phase != notStarted {
		t.Fatalf("phase = %d, want not started", f.mutation.Status.Phase)
	}
	f.server.failure = ""
	f.step(proposed)
}

func TestStatusUpdateOfTargetDoesNotAbort(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.deploymentStatus(1, 1, 0)
	f.step(inProgress)
	f.deploymentStatus(1, 2, 0)
	f.step(completed)
	f.wantImage(fixedImage)
}

func TestChangedTargetIsProposedAgain(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.deployment.Spec.Template.Spec.Containers[0].Image = "registry.example/checkout:1.5x"
	f.must(testClient.Update(context.Background(), f.deployment))
	f.failingPod("checkout-3-x", "registry.example/checkout:1.5x")
	f.step(notStarted)
	f.step(proposed)
	if got := f.mutation.Status.CurrentImage; got != "registry.example/checkout:1.5x" {
		t.Fatalf("current image = %s", got)
	}
}

func TestSelfHealedTargetNeedsNoChange(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.must(testClient.Delete(context.Background(), f.pod, client.GracePeriodSeconds(0)))
	f.step(successful)
	f.wantImage(brokenImage)
}

func TestLostStatusWriteKeepsTheRecord(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.step(inProgress)
	fail := true
	f.reconciler.Client = interceptor.NewClient(testClient, interceptor.Funcs{
		SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, o client.Object, opts ...client.SubResourceUpdateOption) error {
			if fail {
				fail = false
				return errors.New("injected")
			}
			return c.SubResource(sub).Update(ctx, o, opts...)
		}})
	if _, err := f.reconcile(); err == nil {
		t.Fatal("expected the injected error")
	}
	f.wantImage(fixedImage)
	f.step(completed)
	if f.mutation.Status.Attempts != 1 || f.mutation.Status.PolicyDecision != "approved" {
		t.Fatalf("status = %+v", f.mutation.Status)
	}
}

func TestConcurrentUpdateIsNoFailedAttempt(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.step(inProgress)
	raced := false
	f.reconciler.Executor = interceptor.NewClient(testClient, interceptor.Funcs{
		Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
			if !raced {
				raced = true
				f.deploymentStatus(1, 1, 0)
			}
			return c.Patch(ctx, o, p, opts...)
		}})
	f.step(inProgress)
	f.wantImage(brokenImage)
	f.step(completed)
	if f.mutation.Status.Attempts != 1 {
		t.Fatalf("attempts = %d, want 1", f.mutation.Status.Attempts)
	}
}

func TestUnhealthyChangeIsRolledBackUntilAttemptsRunOut(t *testing.T) {
	short := &metav1.Duration{Duration: time.Millisecond}
	f := newFixture(t, corev1alpha1.AutoRemediation{Mode: corev1alpha1.AutoRemediationModeAuto, MaxAttempts: 2, Cooldown: short, VerificationTimeout: short})
	for attempt, want := range []corev1alpha1.AutoRemediationPhase{notStarted, failed} {
		f.step(proposed)
		image := f.mutation.Status.ProposedImage
		f.step(inProgress)
		f.step(completed)
		f.wantImage(image)
		time.Sleep(1100 * time.Millisecond) // timestamps have second precision
		f.step(rollingBack)
		f.step(want)
		f.wantImage(brokenImage)
		if got := len(f.mutation.Status.FailedImages); got != attempt+1 {
			t.Fatalf("failed images = %v", f.mutation.Status.FailedImages)
		}
	}
	f.step(failed)
	if images := f.mutation.Status.FailedImages; images[0] == images[1] {
		t.Fatalf("the same image was tried twice: %v", images)
	}
}

func TestRollbackLeavesForeignChangeAlone(t *testing.T) {
	f := newFixture(t, auto)
	f.step(proposed)
	f.step(inProgress)
	f.step(completed)
	f.wantImage(fixedImage)
	f.deployment.Spec.Template.Spec.Containers[0].Image = "registry.example/checkout:by-hand"
	f.must(testClient.Update(context.Background(), f.deployment))
	f.step(aborted)
	f.wantImage("registry.example/checkout:by-hand")
}

func TestMaxInFlight(t *testing.T) {
	first, second := newFixture(t, auto), newFixture(t, auto)
	first.step(proposed)
	second.step(proposed)
	first.step(inProgress)
	second.step(proposed)
	first.step(completed)
	second.step(proposed)
	first.deploymentStatus(3, 3, 3)
	first.step(successful)
	second.step(inProgress)
}

func TestManagedTargetIsOnlyProposed(t *testing.T) {
	f := newFixture(t, auto)
	f.deployment.Annotations = map[string]string{"argocd.argoproj.io/tracking-id": "shop:apps/Deployment"}
	f.must(testClient.Update(context.Background(), f.deployment))
	f.step(proposed)
	f.step(proposed)
	f.wantImage(brokenImage)
	if !strings.Contains(f.mutation.Status.Message, "Argo CD") {
		t.Fatalf("message = %q", f.mutation.Status.Message)
	}
}

func TestServersAreNotSharedBetweenResources(t *testing.T) {
	a, b := newFixture(t, corev1alpha1.AutoRemediation{}), newFixture(t, corev1alpha1.AutoRemediation{})
	a.reconciler = b.reconciler // one controller serves both
	a.step(proposed)
	b.step(proposed)
	if len(a.server.requests) != 1 || len(b.server.requests) != 1 {
		t.Fatalf("requests: a=%d b=%d, want one each", len(a.server.requests), len(b.server.requests))
	}
}

func TestOnlyRestartsPassTheStatusPredicate(t *testing.T) {
	update := func(from, to corev1alpha1.AutoRemediationPhase) bool {
		return restarted.Update(event.UpdateEvent{
			ObjectOld: &corev1alpha1.Mutation{Status: corev1alpha1.MutationStatus{Phase: from}},
			ObjectNew: &corev1alpha1.Mutation{Status: corev1alpha1.MutationStatus{Phase: to}},
		})
	}
	if !update(failed, notStarted) || update(notStarted, notStarted) || update(pending, successful) {
		t.Fatal("unexpected predicate result")
	}
}
