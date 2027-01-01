package policy

import (
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

const deploymentYAML = `apiVersion: apps/v1
kind: Deployment
metadata: {name: checkout, namespace: shop, uid: u1, resourceVersion: "10"}
spec:
  replicas: 2
  template:
    spec:
      serviceAccountName: checkout
      containers:
      - {name: app, image: "registry.example/checkout:broken"}
      - {name: sidecar, image: "busybox:1"}
`

func object(t *testing.T, data string) *unstructured.Unstructured {
	t.Helper()
	u := &unstructured.Unstructured{}
	if err := yaml.Unmarshal([]byte(data), &u.Object); err != nil {
		t.Fatal(err)
	}
	return u
}

func TestEvaluate(t *testing.T) {
	fixed := strings.Replace(deploymentYAML, "checkout:broken", "checkout:fixed", 1)
	for _, tc := range []struct {
		name     string
		live     string
		proposed string
		mutate   func(in *Input)
		reason   string // empty means allowed
	}{
		{name: "one image replacement", proposed: fixed},
		{name: "status and scaling changes do not matter", proposed: fixed, mutate: func(in *Input) {
			for _, o := range []*unstructured.Unstructured{in.Live, in.Proposed} {
				o.SetResourceVersion("99")
				_ = unstructured.SetNestedField(o.Object, int64(7), "spec", "replicas")
			}
		}},
		{name: "another field", proposed: strings.Replace(deploymentYAML, "replicas: 2", "replicas: 3", 1), reason: "path is not allowlisted: /spec/replicas"},
		{name: "service account", proposed: strings.Replace(deploymentYAML, "serviceAccountName: checkout", "serviceAccountName: admin", 1), reason: "path is not allowlisted"},
		{name: "two changes", proposed: strings.Replace(fixed, "busybox:1", "busybox:2", 1), reason: "changes 2 paths"},
		{name: "no change", proposed: deploymentYAML, reason: "changes 0 paths"},
		{name: "added container", proposed: fixed + "      - {name: extra, image: x}\n", reason: "changes 2 paths"},
		{name: "another namespace", proposed: strings.Replace(fixed, "namespace: shop", "namespace: other", 1), reason: "must exactly match target"},
		{name: "another repository", proposed: strings.Replace(deploymentYAML, "registry.example/checkout:broken", "docker.io/evil/backdoor:latest", 1), reason: "neither the current one nor in allowedRepositories"},
		{name: "restore ignores the repository", proposed: strings.Replace(deploymentYAML, "registry.example/checkout:broken", "docker.io/other/app:1", 1), mutate: func(in *Input) { in.Restore = true }},
		{name: "recreated object", proposed: fixed, mutate: func(in *Input) { in.UID = "u2" }, reason: "UID does not match"},
		{name: "missing UID", proposed: fixed, mutate: func(in *Input) { in.UID = "" }, reason: "UID does not match"},
		{name: "image changed since", proposed: fixed, mutate: func(in *Input) { in.CurrentImage = "registry.example/checkout:older" }, reason: "changed since the proposal"},
		{name: "controlled target", proposed: fixed, mutate: func(in *Input) {
			yes := true
			for _, o := range []*unstructured.Unstructured{in.Live, in.Proposed} {
				o.SetOwnerReferences([]metav1.OwnerReference{{APIVersion: "example.io/v1", Kind: "App", Name: "a", UID: "x", Controller: &yes}})
			}
		}, reason: "controlled by App a"},
		{name: "Job is unsupported", live: strings.NewReplacer("apps/v1", "batch/v1", "Deployment", "Job").Replace(deploymentYAML), proposed: strings.NewReplacer("apps/v1", "batch/v1", "Deployment", "Job").Replace(fixed), reason: "no remediation policy registered"},
		{name: "same kind in another group", live: strings.Replace(deploymentYAML, "apps/v1", "example.io/v1", 1), proposed: strings.Replace(fixed, "apps/v1", "example.io/v1", 1), reason: "no remediation policy registered"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.live == "" {
				tc.live = deploymentYAML
			}
			in := Input{Live: object(t, tc.live), Proposed: object(t, tc.proposed), UID: "u1", CurrentImage: "registry.example/checkout:broken"}
			if tc.mutate != nil {
				tc.mutate(&in)
			}
			got := Evaluate(in)
			if got.Allowed != (tc.reason == "") || !strings.Contains(got.Reason, tc.reason) {
				t.Fatalf("allowed=%v reason=%q, want reason containing %q", got.Allowed, got.Reason, tc.reason)
			}
			if got.Allowed && (len(got.Patch) != 1 || got.Patch[0].Path != "/spec/template/spec/containers/0/image") {
				t.Fatalf("patch = %+v", got.Patch)
			}
		})
	}
}

func TestImageAllowed(t *testing.T) {
	for _, tc := range []struct {
		current, proposed string
		allowed           []string
		ok                bool
	}{
		{"nginx:1", "nginx:2", nil, true},
		{"nginx:1", "docker.io/library/nginx:2", nil, true},
		{"nginx:1", "nginx@sha256:" + strings.Repeat("a", 64), nil, true},
		{"nginxxx", "nginx", nil, false},
		{"nginxxx", "nginx", []string{"nginx"}, true},
		{"nginxxx", "nginx", []string{"docker.io/library/*"}, true},
		{"nginx:1", "evil.io/library/nginx:1", nil, false},
		{"ghcr.io/acme/app:1", "ghcr.io/acme/app2:1", nil, false},
		{"ghcr.io/x/y:1", "ghcr.io/acme/app:1", []string{"ghcr.io/acme/*"}, true},
		{"ghcr.io/x/y:1", "ghcr.io/acme-evil/app:1", []string{"ghcr.io/acme/*"}, false},
		{"ghcr.io/x/y:1", "ghcr.io/acme/app:1", []string{"/*", "*", ""}, false},
		{"nginx:1", "nginx:bad tag", nil, false},
		{"bad ref::", "nginx:1", nil, false},
	} {
		if err := ImageAllowed(tc.current, tc.proposed, tc.allowed); (err == nil) != tc.ok {
			t.Errorf("ImageAllowed(%q, %q, %v) = %v, want ok=%v", tc.current, tc.proposed, tc.allowed, err, tc.ok)
		}
	}
}

func TestManualOnly(t *testing.T) {
	for _, tc := range []struct {
		name, kind          string
		labels, annotations map[string]string
		manual              bool
	}{
		{name: "plain", kind: "Deployment"},
		{name: "argo", kind: "Deployment", annotations: map[string]string{"argocd.argoproj.io/tracking-id": "x"}, manual: true},
		{name: "flux", kind: "Deployment", labels: map[string]string{"kustomize.toolkit.fluxcd.io/name": "x"}, manual: true},
		{name: "helm", kind: "Deployment", annotations: map[string]string{"meta.helm.sh/release-name": "x"}, manual: true},
		{name: "statefulset", kind: "StatefulSet", manual: true},
	} {
		o := &unstructured.Unstructured{Object: map[string]any{}}
		o.SetKind(tc.kind)
		o.SetLabels(tc.labels)
		o.SetAnnotations(tc.annotations)
		if got := ManualOnly(o); (got != "") != tc.manual {
			t.Errorf("%s: ManualOnly = %q, want manual=%v", tc.name, got, tc.manual)
		}
	}
}
