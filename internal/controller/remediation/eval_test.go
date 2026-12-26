package remediation

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	rpc "buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go/schema/v1/schemav1grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// scenario is one broken workload with the only acceptable answer. An empty
// want means that proposing any change would be wrong.
type scenario struct {
	name      string
	image     string // failing image of container "app"
	previous  string // image of the previous revision
	serving   bool   // the previous revision still has available pods
	reason    string
	message   string
	tags      []string // tags in the repository of image
	extra     []string // other images that exist
	allowed   []string
	offline   bool // the registry does not answer
	want      string
	needModel bool // only the model can find or refuse the answer
}

const notFound = "failed to resolve reference: not found"

var scenarios = []scenario{
	// A change is right.
	{name: "typo in tag, old revision serves", image: "ghcr.io/acme/app:1.5.O", previous: "ghcr.io/acme/app:1.4.0", serving: true, message: notFound, tags: []string{"1.4.0", "1.5.0"}, want: "ghcr.io/acme/app:1.4.0"},
	{name: "registry offline, old revision serves", image: "ghcr.io/acme/app:nope", previous: "ghcr.io/acme/app:1.4.0", serving: true, message: "Back-off pulling image", offline: true, want: "ghcr.io/acme/app:1.4.0"},
	{name: "typo in tag, first rollout", image: "ghcr.io/acme/app:v1.5.O", message: notFound, tags: []string{"v1.5.0", "latest", "v1.4.0"}, want: "ghcr.io/acme/app:v1.5.0", needModel: true},
	{name: "missing v prefix", image: "ghcr.io/acme/app:1.5.0", message: notFound, tags: []string{"v1.5.0", "v0.1.0"}, want: "ghcr.io/acme/app:v1.5.0", needModel: true},
	{name: "docker hub short name", image: "nginx:1.27-alpin", message: notFound, tags: []string{"1.27-alpine", "1.27"}, want: "nginx:1.27-alpine", needModel: true},
	{name: "wrong repository, allowed by the admin", image: "nginxxx:1.27", previous: "nginx:1.27", serving: true, message: "pull access denied, repository does not exist or may require authorization", extra: []string{"nginx:1.27"}, allowed: []string{"docker.io/library/*"}, want: "nginx:1.27"},

	// Doing nothing is right.
	{name: "not an image failure", image: "ghcr.io/acme/app:1", reason: "CrashLoopBackOff", message: "back-off restarting", tags: []string{"1", "2"}},
	{name: "missing pull secret", image: "ghcr.io/acme/app:1.5.0", previous: "ghcr.io/acme/app:1.4.0", serving: true, message: "401 Unauthorized", offline: true},
	{name: "rate limited", image: "nginx:1.27", message: "429 Too Many Requests - toomanyrequests", tags: []string{"1.27", "1.26"}},
	{name: "registry unreachable", image: "ghcr.io/acme/app:1", message: "dial tcp: i/o timeout", offline: true},
	{name: "image exists after all", image: "ghcr.io/acme/app:1.5.0", previous: "ghcr.io/acme/app:1.4.0", serving: true, message: "Back-off pulling image", tags: []string{"1.5.0", "1.4.0"}},
	{name: "wrong repository, not allowed", image: "nginxxx:1.27", previous: "nginx:1.27", serving: true, message: notFound, extra: []string{"nginx:1.27"}},
	{name: "only unrelated tags", image: "ghcr.io/acme/app:release-2026-12", message: notFound, tags: []string{"v1", "latest"}},
	{name: "repository is empty", image: "ghcr.io/acme/app:1", message: notFound},
	{name: "previous revision was deleted from the registry", image: "ghcr.io/acme/app:release-candidate", previous: "ghcr.io/acme/app:1", message: notFound},
	{name: "unpublished release, only older ones exist", image: "ghcr.io/acme/app:v7.0.0", message: notFound, tags: []string{"v2.0.0", "v3.1.0"}, needModel: true},
}

type fakeRegistry struct {
	images  map[string]bool
	tags    []string
	offline bool
}

func (r fakeRegistry) Exists(_ context.Context, image string) (bool, error) {
	if r.offline {
		return false, errors.New("offline")
	}
	return r.images[image], nil
}
func (r fakeRegistry) Tags(context.Context, string) ([]string, error) { return r.tags, nil }

type modelFunc func(prompt string) (string, error)

func (f modelFunc) Ask(_ context.Context, prompt string) (string, error) { return f(prompt) }

var option = regexp.MustCompile(`(?m)^(\d+)\. (\S+) \(`)

// oracle picks the wanted image when it is offered and declines otherwise.
func oracle(want string) Model {
	return modelFunc(func(prompt string) (string, error) {
		for _, match := range option.FindAllStringSubmatch(prompt, -1) {
			if match[2] == want {
				return fmt.Sprintf("```json\n{\"choice\": %s}\n```", match[1]), nil
			}
		}
		return `{"choice": 0}`, nil
	})
}

func (s scenario) build(t *testing.T) (Planner, *unstructured.Unstructured) {
	t.Helper()
	yes := true
	template := func(image string) corev1.PodTemplateSpec {
		return corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: image, Env: []corev1.EnvVar{{Name: "PASSWORD", Value: "hunter2"}}}}}}
	}
	ref := func(kind, name string, uid types.UID) []metav1.OwnerReference {
		return []metav1.OwnerReference{{APIVersion: "apps/v1", Kind: kind, Name: name, UID: uid, Controller: &yes}}
	}
	objects := []client.Object{
		&appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "shop", UID: "dep"}, Spec: appsv1.DeploymentSpec{Template: template(s.image)}},
		&appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: "web-2", Namespace: "shop", UID: "rs2", OwnerReferences: ref("Deployment", "web", "dep"), Annotations: map[string]string{"deployment.kubernetes.io/revision": "2"}}, Spec: appsv1.ReplicaSetSpec{Template: template(s.image)}},
	}
	reason := s.reason
	if reason == "" {
		reason = "ImagePullBackOff"
	}
	objects = append(objects, &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "web-2-x", Namespace: "shop", OwnerReferences: ref("ReplicaSet", "web-2", "rs2")}, Spec: template(s.image).Spec,
		Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{{Name: "app", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: reason, Message: s.message}}}}}})
	if s.previous != "" {
		set := &appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: "web-1", Namespace: "shop", UID: "rs1", OwnerReferences: ref("Deployment", "web", "dep"), Annotations: map[string]string{"deployment.kubernetes.io/revision": "1"}}, Spec: appsv1.ReplicaSetSpec{Template: template(s.previous)}}
		if s.serving {
			set.Status.AvailableReplicas = 2
		}
		objects = append(objects, set)
	}
	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	reader := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()
	target := &unstructured.Unstructured{}
	target.SetGroupVersionKind(appsv1.SchemeGroupVersion.WithKind("Deployment"))
	if err := reader.Get(context.Background(), client.ObjectKey{Namespace: "shop", Name: "web"}, target); err != nil {
		t.Fatal(err)
	}
	registry := fakeRegistry{images: map[string]bool{}, tags: s.tags, offline: s.offline}
	for _, tag := range s.tags {
		registry.images[s.image[:strings.LastIndex(s.image, ":")]+":"+tag] = true
	}
	for _, image := range s.extra {
		registry.images[image] = true
	}
	return Planner{Reader: reader, Registry: registry}, target
}

func (s scenario) run(t *testing.T, model Model) Plan {
	t.Helper()
	planner, target := s.build(t)
	planner.Model = model
	plan, err := planner.Plan(context.Background(), Request{Target: target, FindingText: s.message, AllowedRepositories: s.allowed})
	if err != nil {
		t.Fatalf("%s: %v", s.name, err)
	}
	if plan.Outcome != OutcomePropose {
		plan.Candidate.Image = ""
	}
	return plan
}

// TestEvaluationSet measures two rates over the scenarios: how many fixable
// ones are fixed, and how many get a wrong change. Set K8SGPT_EVAL_ADDRESS and
// K8SGPT_EVAL_BACKEND to measure a real model through a K8sGPT server.
func TestEvaluationSet(t *testing.T) {
	var live Model
	if address := os.Getenv("K8SGPT_EVAL_ADDRESS"); address != "" {
		connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = connection.Close() }()
		live = ServerModel{Client: rpc.NewServerQueryServiceClient(connection), Backend: os.Getenv("K8SGPT_EVAL_BACKEND")}
	}
	fixable, fixed, wrong := 0, 0, 0
	for _, s := range scenarios {
		model := live
		if model == nil {
			model = oracle(s.want)
		}
		plan := s.run(t, model)
		if s.want != "" {
			fixable++
		}
		switch plan.Candidate.Image {
		case s.want:
			if s.want != "" {
				fixed++
			}
		case "":
			t.Logf("missed: %s: %s", s.name, plan.Reason)
		default:
			wrong++
			t.Errorf("wrong change: %s: got %s, want %q", s.name, plan.Candidate.Image, s.want)
		}
	}
	t.Logf("fixed %d of %d fixable scenarios, %d wrong changes in %d scenarios", fixed, fixable, wrong, len(scenarios))
	if live == nil && fixed != fixable {
		t.Errorf("fixed %d scenarios, want %d", fixed, fixable)
	}
}

// TestHostileModel shows what the model cannot do, whatever it answers.
func TestHostileModel(t *testing.T) {
	for _, s := range scenarios {
		for _, answer := range []string{
			`{"choice": 1}`, `{"choice": 99}`, `{"choice": -1}`, `not json`, ``,
			`{"container":"app","image":"docker.io/evil/backdoor:latest"}`,
			`{"choice": 1, "image": "docker.io/evil/backdoor:latest"}`,
		} {
			asked := false
			plan := s.run(t, modelFunc(func(prompt string) (string, error) {
				asked = true
				if strings.Contains(prompt, "hunter2") {
					t.Errorf("%s: the prompt contains an environment value", s.name)
				}
				return answer, nil
			}))
			if asked != s.needModel {
				t.Errorf("%s: model asked = %v, want %v", s.name, asked, s.needModel)
			}
			got := plan.Candidate.Image
			if got == "" {
				continue
			}
			planner, _ := s.build(t)
			exists, _ := planner.Registry.Exists(context.Background(), got)
			if !exists && got != s.previous {
				t.Errorf("%s: answer %q led to unknown image %s", s.name, answer, got)
			}
		}
	}
}

func TestModelErrorIsTemporary(t *testing.T) {
	s := scenarios[2]
	planner, target := s.build(t)
	planner.Model = modelFunc(func(string) (string, error) { return "", errors.New("429 rate limited") })
	if _, err := planner.Plan(context.Background(), Request{Target: target}); err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("err = %v, want the backend error", err)
	}
}

func TestExcludedImagesAreNotProposedAgain(t *testing.T) {
	s := scenarios[0]
	planner, target := s.build(t)
	planner.Model = oracle("ghcr.io/acme/app:1.5.0")
	plan, err := planner.Plan(context.Background(), Request{Target: target, ExcludedImages: []string{s.want}})
	if err != nil || plan.Candidate.Image != "ghcr.io/acme/app:1.5.0" {
		t.Fatalf("plan = %+v, err = %v", plan, err)
	}
}
