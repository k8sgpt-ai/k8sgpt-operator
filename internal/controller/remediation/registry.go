package remediation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const registryTimeout = 15 * time.Second

// Registry answers which image references exist.
type Registry interface {
	Exists(ctx context.Context, image string) (bool, error)
	Tags(ctx context.Context, repository string) ([]string, error)
}

type remoteRegistry struct {
	keychain  authn.Keychain
	transport http.RoundTripper
}

// NewRegistry returns a Registry that authenticates with keychain. The image
// reference is chosen by whoever owns the workload, so connections to loopback
// and link-local addresses, such as cloud metadata services, are refused.
func NewRegistry(keychain authn.Keychain) Registry {
	dialer := &net.Dialer{Timeout: 5 * time.Second, Control: refuseLocal}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.DialContext = dialer.DialContext
	return &remoteRegistry{keychain: keychain, transport: t}
}

func refuseLocal(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return fmt.Errorf("registry address %s is not allowed", host)
	}
	return nil
}

func (r *remoteRegistry) options(ctx context.Context) []remote.Option {
	return []remote.Option{remote.WithContext(ctx), remote.WithAuthFromKeychain(r.keychain), remote.WithTransport(r.transport)}
}

func (r *remoteRegistry) Exists(ctx context.Context, image string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, registryTimeout)
	defer cancel()
	ref, err := name.ParseReference(image)
	if err != nil {
		return false, nil
	}
	_, err = remote.Head(ref, r.options(ctx)...)
	var response *transport.Error
	if errors.As(err, &response) && response.StatusCode == http.StatusNotFound {
		return false, nil
	}
	return err == nil, err
}

func (r *remoteRegistry) Tags(ctx context.Context, repository string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, registryTimeout)
	defer cancel()
	repo, err := name.NewRepository(repository)
	if err != nil {
		return nil, err
	}
	return remote.List(repo, r.options(ctx)...)
}

// PullSecretKeychain reads the imagePullSecrets of the pod template of target.
// Unreadable secrets are an error, so a lookup never silently runs anonymously.
func PullSecretKeychain(ctx context.Context, reader client.Reader, target *unstructured.Unstructured) (authn.Keychain, error) {
	spec, err := podSpecOf(target)
	if err != nil {
		return nil, err
	}
	keychain := secretKeychain{}
	for _, ref := range spec.ImagePullSecrets {
		secret := &corev1.Secret{}
		if err := reader.Get(ctx, client.ObjectKey{Namespace: target.GetNamespace(), Name: ref.Name}, secret); err != nil {
			return nil, fmt.Errorf("read imagePullSecret: %w", err)
		}
		config := struct {
			Auths map[string]authn.AuthConfig `json:"auths"`
		}{}
		if err := json.Unmarshal(secret.Data[corev1.DockerConfigJsonKey], &config); err != nil {
			return nil, fmt.Errorf("imagePullSecret %s is not a valid docker config", ref.Name)
		}
		for server, auth := range config.Auths {
			keychain[registryHost(server)] = auth
		}
	}
	return keychain, nil
}

type secretKeychain map[string]authn.AuthConfig

func (k secretKeychain) Resolve(resource authn.Resource) (authn.Authenticator, error) {
	if auth, ok := k[registryHost(resource.RegistryStr())]; ok {
		return authn.FromConfig(auth), nil
	}
	return authn.Anonymous, nil
}

func registryHost(server string) string {
	server = strings.TrimPrefix(strings.TrimPrefix(server, "https://"), "http://")
	host, _, _ := strings.Cut(server, "/")
	if host == "docker.io" || host == "registry-1.docker.io" {
		return name.DefaultRegistry
	}
	return host
}
