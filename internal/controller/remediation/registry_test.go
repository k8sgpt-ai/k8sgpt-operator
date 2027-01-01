package remediation

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestRegistryClient(t *testing.T) {
	server := httptest.NewServer(registry.New())
	defer server.Close()
	repository := strings.TrimPrefix(server.URL, "http://") + "/acme/app"
	tag, err := name.NewTag(repository + ":1.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := remote.Write(tag, empty.Image); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	r := &remoteRegistry{keychain: authn.NewMultiKeychain(), transport: server.Client().Transport}
	for image, want := range map[string]bool{repository + ":1.0": true, repository + ":2.0": false, "not a reference": false} {
		if got, err := r.Exists(ctx, image); err != nil || got != want {
			t.Errorf("Exists(%s) = %v, %v, want %v", image, got, err, want)
		}
	}
	if tags, err := r.Tags(ctx, repository); err != nil || len(tags) != 1 || tags[0] != "1.0" {
		t.Errorf("Tags = %v, %v", tags, err)
	}
	// The production transport must not reach local services.
	if _, err := NewRegistry(authn.NewMultiKeychain()).Exists(ctx, repository+":1.0"); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("loopback registry: err = %v, want it refused", err)
	}
}

func TestRefuseLocal(t *testing.T) {
	for address, refused := range map[string]bool{"169.254.169.254:80": true, "127.0.0.1:443": true, "[::1]:443": true, "[fe80::1]:443": true, "10.0.0.5:443": false, "140.82.112.33:443": false} {
		if err := refuseLocal("tcp", address, nil); (err != nil) != refused {
			t.Errorf("refuseLocal(%s) = %v, want refused=%v", address, err, refused)
		}
	}
}

func TestPullSecretKeychain(t *testing.T) {
	target := &unstructured.Unstructured{Object: map[string]any{"apiVersion": "v1", "kind": "Pod", "metadata": map[string]any{"name": "p", "namespace": "shop"},
		"spec": map[string]any{"imagePullSecrets": []any{map[string]any{"name": "pull"}}}}}
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "pull", Namespace: "shop"}, Data: map[string][]byte{
		corev1.DockerConfigJsonKey: []byte(`{"auths":{"https://index.docker.io/v1/":{"username":"hub","password":"a"},"ghcr.io":{"auth":"Z2g6Yg=="}}}`)}}
	keychain, err := PullSecretKeychain(context.Background(), fake.NewClientBuilder().WithObjects(secret).Build(), target)
	if err != nil {
		t.Fatal(err)
	}
	for image, user := range map[string]string{"nginx:1": "hub", "ghcr.io/acme/app:1": "gh", "quay.io/acme/app:1": ""} {
		ref, _ := name.ParseReference(image)
		auth, err := keychain.Resolve(ref.Context())
		if err != nil {
			t.Fatal(err)
		}
		config, err := auth.Authorization()
		if err != nil || config.Username != user {
			t.Errorf("%s: username = %q, %v, want %q", image, config.Username, err, user)
		}
	}
	if _, err := PullSecretKeychain(context.Background(), fake.NewClientBuilder().Build(), target); err == nil {
		t.Error("a missing pull secret must be an error")
	}
}
