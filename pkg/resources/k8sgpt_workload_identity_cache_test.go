package resources

import (
	"testing"

	"github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func azureWorkloadIdentityWithRemoteCacheConfig(enabled bool) v1alpha1.K8sGPT {
	config := v1alpha1.K8sGPT{
		TypeMeta: metav1.TypeMeta{
			Kind:       "K8sGPT",
			APIVersion: "core.k8sgpt.ai/v1alpha1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-k8sgpt",
			Namespace: "test-namespace",
			UID:       "test-uid",
		},
		Spec: v1alpha1.K8sGPTSpec{
			Repository:      "ghcr.io/k8sgpt-ai/k8sgpt",
			Version:         "v0.4.1",
			ImagePullPolicy: v1.PullAlways,
			AI: &v1alpha1.AISpec{
				Backend:   "azureopenai",
				Model:     "gpt-4o-mini",
				MaxTokens: "2048",
				Topk:      "50",
			},
			RemoteCache: &v1alpha1.RemoteCacheRef{
				Credentials: &v1alpha1.CredentialsRef{Name: "cache-creds"},
				Azure:       &v1alpha1.AzureBackend{},
			},
		},
	}
	if enabled {
		config.Spec.AI.AzureWorkloadIdentity = &v1alpha1.AzureWorkloadIdentity{
			Enabled:  ptr.To(true),
			ClientID: "client-id",
			TenantID: "tenant-id",
		}
	}
	return config
}

// The Azure SDK signs in with the identity's client ID first and stops at the
// first credential that also has a secret, so a remote cache secret would keep
// the cache from using the workload identity.
func Test_GetDeploymentWithAzureWorkloadIdentityOmitsRemoteCacheSecret(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, appsv1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()

	deployment, err := GetDeployment(azureWorkloadIdentityWithRemoteCacheConfig(true), false, fakeClient, "k8sgpt-sa")
	require.NoError(t, err)
	require.NotNil(t, deployment)

	env := deployment.Spec.Template.Spec.Containers[0].Env
	assert.Nil(t, findEnvVar(env, "AZURE_CLIENT_SECRET"),
		"workload identity must not be paired with the cache's client secret")
	require.NotNil(t, findEnvVar(env, "AZURE_CLIENT_ID"))
	require.NotNil(t, findEnvVar(env, "AZURE_TENANT_ID"))
	assert.Equal(t, azureWorkloadIdentityClientIDEnvVar, findEnvVar(env, "AZURE_CLIENT_ID").Name)
}

func Test_GetDeploymentWithoutAzureWorkloadIdentityKeepsRemoteCacheSecret(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, appsv1.AddToScheme(scheme))
	require.NoError(t, v1.AddToScheme(scheme))
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()

	deployment, err := GetDeployment(azureWorkloadIdentityWithRemoteCacheConfig(false), false, fakeClient, "k8sgpt-sa")
	require.NoError(t, err)
	require.NotNil(t, deployment)

	env := deployment.Spec.Template.Spec.Containers[0].Env
	secret := findEnvVar(env, "AZURE_CLIENT_SECRET")
	require.NotNil(t, secret, "the cache still needs its own client secret")
	require.NotNil(t, secret.ValueFrom)
	require.NotNil(t, secret.ValueFrom.SecretKeyRef)
	assert.Equal(t, "cache-creds", secret.ValueFrom.SecretKeyRef.Name)
	assert.Equal(t, "azure_client_secret", secret.ValueFrom.SecretKeyRef.Key)
}
