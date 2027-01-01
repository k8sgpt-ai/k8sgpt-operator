/*
Copyright 2023 K8sGPT Contributors.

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

package v1alpha1

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

type Backstage struct {
	Enabled bool `json:"enabled,omitempty"`
}

type SecretRef struct {
	Name string `json:"name,omitempty"`
	Key  string `json:"key,omitempty"`
}

type ExtraOptionsRef struct {
	Backstage          *Backstage `json:"backstage,omitempty"`
	ServiceAccountIRSA string     `json:"serviceAccountIRSA,omitempty"`
}

type CredentialsRef struct {
	Name string `json:"name,omitempty"`
}

type RemoteCacheRef struct {
	Credentials *CredentialsRef   `json:"credentials,omitempty"`
	GCS         *GCSBackend       `json:"gcs,omitempty"`
	S3          *S3Backend        `json:"s3,omitempty"`
	Azure       *AzureBackend     `json:"azure,omitempty"`
	Interplex   *InterplexBackend `json:"interplex,omitempty"`
}

type InterplexBackend struct {
	Endpoint string `json:"endpoint,omitempty"`
}

type S3Backend struct {
	BucketName string `json:"bucketName,omitempty"`
	Region     string `json:"region,omitempty"`
}

type AzureBackend struct {
	StorageAccount string `json:"storageAccount,omitempty"`
	ContainerName  string `json:"containerName,omitempty"`
}

type Connection struct {
	Url  string `json:"url,omitempty"`
	Port int    `json:"port,omitempty"`
}

type CustomAnalyzer struct {
	Name       string      `json:"name,omitempty"`
	Connection *Connection `json:"connection,omitempty"`
}

type GCSBackend struct {
	BucketName string `json:"bucketName,omitempty"`
	Region     string `json:"region,omitempty"`
	ProjectId  string `json:"projectId,omitempty"`
}

type WebhookRef struct {
	// +kubebuilder:validation:Enum=slack;mattermost;cloudevents
	Type     string     `json:"type,omitempty"`
	Endpoint string     `json:"webhook,omitempty"`
	Channel  string     `json:"channel,omitempty"`
	UserName string     `json:"username,omitempty"`
	IconURL  string     `json:"icon_url,omitempty"`
	Secret   *SecretRef `json:"secret,omitempty"`
}

type BackOff struct {
	// +kubebuilder:default:=false
	Enabled bool `json:"enabled"`
	// +kubebuilder:default:=5
	MaxRetries int `json:"maxRetries"`
}

// AutoRemediationMode decides what happens with a remediation proposal.
type AutoRemediationMode string

const (
	// AutoRemediationModePropose only records proposals. Nothing is applied.
	AutoRemediationModePropose AutoRemediationMode = "Propose"
	// AutoRemediationModeApprove applies a proposal after its exact patch hash is
	// copied to spec.approvedPatchHash of the Mutation.
	AutoRemediationModeApprove AutoRemediationMode = "Approve"
	// AutoRemediationModeAuto applies proposals that pass the policy unattended.
	AutoRemediationModeAuto AutoRemediationMode = "Auto"
)

// RegistryLookup controls whether the operator asks the container registry of
// a failing image which references exist.
type RegistryLookup string

const (
	RegistryLookupDisabled    RegistryLookup = "Disabled"
	RegistryLookupAnonymous   RegistryLookup = "Anonymous"
	RegistryLookupPullSecrets RegistryLookup = "PullSecrets"
)

type AutoRemediation struct {
	// Enabled also acts as the kill switch: when false the operator stops all
	// remediation writes, including those of Mutations already in progress.
	// +kubebuilder:default:=false
	Enabled bool `json:"enabled"`
	// Mode is Propose (record only), Approve (apply after a human approves the
	// exact patch) or Auto (apply unattended).
	// +kubebuilder:validation:Enum=Propose;Approve;Auto
	// +kubebuilder:default:=Propose
	Mode AutoRemediationMode `json:"mode,omitempty"`
	// Deprecated: textual similarity is retained for API compatibility only.
	// Execution is authorized by the deterministic remediation policy.
	// +kubebuilder:default="90"
	SimilarityRequirement string `json:"similarityRequirement"`
	// Resources is an exact allowlist of target resource selectors. Use Kind for
	// legacy matching, group/Kind (for example apps/Deployment), or
	// group/version/Kind (for example apps/v1/Deployment).
	// An enabled selector only makes a finding eligible; the remediation policy
	// decides whether a change is allowed.
	// +kubebuilder:default:={"Pod","Deployment"}
	Resources []string `json:"resources"`
	// AllowedRepositories lists image repositories that may be proposed besides
	// the repository the container already uses. An entry is an exact repository
	// (ghcr.io/acme/app) or a prefix ending in /* (ghcr.io/acme/*).
	AllowedRepositories []string `json:"allowedRepositories,omitempty"`
	// RegistryLookup lets the operator query the registry of the failing image to
	// confirm which references exist. PullSecrets additionally authenticates with
	// the imagePullSecrets named in the pod template.
	// +kubebuilder:validation:Enum=Disabled;Anonymous;PullSecrets
	// +kubebuilder:default:=Anonymous
	RegistryLookup RegistryLookup `json:"registryLookup,omitempty"`
	// MaxAttempts limits how many changes are tried for one failing image.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default:=2
	MaxAttempts int `json:"maxAttempts,omitempty"`
	// Cooldown is the minimum time between two changes to the same target.
	// +kubebuilder:default:="10m"
	Cooldown *metav1.Duration `json:"cooldown,omitempty"`
	// VerificationTimeout is how long a change may take to become healthy before
	// it is rolled back.
	// +kubebuilder:default:="10m"
	VerificationTimeout *metav1.Duration `json:"verificationTimeout,omitempty"`
	// MaxInFlight limits how many unverified changes may exist in the cluster
	// before this K8sGPT starts another one.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default:=1
	MaxInFlight int `json:"maxInFlight,omitempty"`
}

// The Effective methods apply the defaults in code as well, because objects
// read through an outdated CRD do not carry them. Unknown modes fail safe.

func (a AutoRemediation) EffectiveMode() AutoRemediationMode {
	switch a.Mode {
	case AutoRemediationModeApprove, AutoRemediationModeAuto:
		return a.Mode
	}
	return AutoRemediationModePropose
}

func (a AutoRemediation) EffectiveRegistryLookup() RegistryLookup {
	if a.RegistryLookup == "" {
		return RegistryLookupAnonymous
	}
	return a.RegistryLookup
}

func (a AutoRemediation) EffectiveMaxAttempts() int {
	if a.MaxAttempts < 1 {
		return 2
	}
	return a.MaxAttempts
}

func (a AutoRemediation) EffectiveMaxInFlight() int {
	if a.MaxInFlight < 1 {
		return 1
	}
	return a.MaxInFlight
}

func (a AutoRemediation) EffectiveCooldown() time.Duration {
	return durationOr(a.Cooldown, 10*time.Minute)
}

func (a AutoRemediation) EffectiveVerificationTimeout() time.Duration {
	return durationOr(a.VerificationTimeout, 10*time.Minute)
}

func durationOr(d *metav1.Duration, fallback time.Duration) time.Duration {
	if d == nil || d.Duration <= 0 {
		return fallback
	}
	return d.Duration
}

type AISpec struct {
	AutoRemediation AutoRemediation `json:"autoRemediation,omitempty"`
	// +kubebuilder:default:=openai
	// +kubebuilder:validation:Enum=ibmwatsonxai;openai;deepseek;localai;azureopenai;amazonbedrock;cohere;amazonsagemaker;google;googlevertexai;customrest
	Backend string   `json:"backend"`
	BackOff *BackOff `json:"backOff,omitempty"`
	BaseUrl string   `json:"baseUrl,omitempty"`
	Region  string   `json:"region,omitempty"`
	// +kubebuilder:validation:Enum=AZURE;AZURE_AD;CLOUDFLARE_AZURE
	AzureAPIType string `json:"azureAPIType,omitempty"`
	// +kubebuilder:default:=gpt-4o-mini
	Model   string     `json:"model,omitempty"`
	Engine  string     `json:"engine,omitempty"`
	Secret  *SecretRef `json:"secret,omitempty"`
	Enabled bool       `json:"enabled,omitempty"`
	// +kubebuilder:default:=true
	Anonymize *bool `json:"anonymized,omitempty"`
	// +kubebuilder:default:=english
	Language      string `json:"language,omitempty"`
	ProxyEndpoint string `json:"proxyEndpoint,omitempty"`
	ProviderId    string `json:"providerId,omitempty"`
	// +kubebuilder:default:="2048"
	MaxTokens string `json:"maxTokens,omitempty"`
	// +kubebuilder:default:="50"
	Topk string `json:"topk,omitempty"`
	// Custom headers to be passed to the AI provider
	// Format: "Key1:Value1,Key2:Value2"
	CustomHeaders string `json:"customHeaders,omitempty"`
}

type Trivy struct {
	Enabled     bool   `json:"enabled,omitempty"`
	SkipInstall bool   `json:"skipInstall,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
}
type Integrations struct {
	Trivy *Trivy `json:"trivy,omitempty"`
}

type ImagePullSecrets struct {
	Name string `json:"name,omitempty"`
}

type AnalysisConfig struct {
	// Interval is the time between analysis runs
	// +kubebuilder:validation:Pattern=`^[0-9]+[smh]$`
	Interval string `json:"interval,omitempty"`
}

// K8sGPTSpec defines the desired state of K8sGPT
type K8sGPTSpec struct {
	Version string `json:"version,omitempty"`
	// +kubebuilder:default:=ghcr.io/k8sgpt-ai/k8sgpt
	Repository       string                       `json:"repository,omitempty"`
	ImagePullPolicy  corev1.PullPolicy            `json:"imagePullPolicy,omitempty"`
	ImagePullSecrets []ImagePullSecrets           `json:"imagePullSecrets,omitempty"`
	Resources        *corev1.ResourceRequirements `json:"resources,omitempty"`
	NoCache          bool                         `json:"noCache,omitempty"`
	CustomAnalyzers  []CustomAnalyzer             `json:"customAnalyzers,omitempty"`
	Filters          []string                     `json:"filters,omitempty"`
	ExtraOptions     *ExtraOptionsRef             `json:"extraOptions,omitempty"`
	// ServiceAccountAnnotations adds annotations to the ServiceAccount that the
	// operator creates for the K8sGPT workload when dynamic RBAC is enabled.
	// This is the primary hook for cloud workload identity integrations such as
	// Azure Workload Identity (azure.workload.identity/client-id) and AWS IRSA.
	// When dynamic RBAC is disabled, configure the static Helm-managed
	// ServiceAccount instead (k8sgpt.serviceAccountAnnotations).
	// If extraOptions.serviceAccountIRSA is set, it takes precedence over an
	// eks.amazonaws.com/role-arn entry in this map.
	ServiceAccountAnnotations map[string]string   `json:"serviceAccountAnnotations,omitempty"`
	Sink                      *WebhookRef         `json:"sink,omitempty"`
	AI                        *AISpec             `json:"ai,omitempty"`
	RemoteCache               *RemoteCacheRef     `json:"remoteCache,omitempty"`
	Integrations              *Integrations       `json:"integrations,omitempty"`
	NodeSelector              map[string]string   `json:"nodeSelector,omitempty"`
	Tolerations               []corev1.Toleration `json:"tolerations,omitempty"`
	TargetNamespace           string              `json:"targetNamespace,omitempty"`
	Analysis                  *AnalysisConfig     `json:"analysis,omitempty"`
	// Define the kubeconfig the Deployment must use.
	// If empty, the Deployment will use the ServiceAccount provided by Kubernetes itself.
	Kubeconfig *SecretRef `json:"kubeconfig,omitempty"`
	// DeploymentLabels allows adding custom labels to the K8sGPT Deployment for
	// organizational tracking, monitoring, logging, and cost allocation purposes.
	DeploymentLabels map[string]string `json:"deploymentLabels,omitempty"`
	// DeploymentAnnotations allows adding custom annotations to the K8sGPT Deployment
	// for integration with monitoring systems and other infrastructure components.
	DeploymentAnnotations map[string]string `json:"deploymentAnnotations,omitempty"`
	// PodLabels allows adding custom labels to the K8sGPT pods for organizational tracking,
	// service mesh integration, and monitoring purposes.
	PodLabels map[string]string `json:"podLabels,omitempty"`
	// PodAnnotations allows adding custom annotations to the K8sGPT pods for integration
	// with service meshes, monitoring systems, and other infrastructure components.
	PodAnnotations map[string]string `json:"podAnnotations,omitempty"`
	// SecurityContext defines the security options the pod should run with.
	// This allows compliance with organizational security policies and pod security standards.
	SecurityContext *corev1.PodSecurityContext `json:"securityContext,omitempty"`
	// ContainerSecurityContext defines the security options the container should run with.
	// This allows setting security constraints like runAsNonRoot, readOnlyRootFilesystem, etc.
	ContainerSecurityContext *corev1.SecurityContext `json:"containerSecurityContext,omitempty"`
}

const (
	OpenAI = "openai"
	// DeepSeek uses an OpenAI-compatible API. The operator translates this to
	// the OpenAI K8sGPT backend and supplies DeepSeek's endpoint.
	DeepSeek        = "deepseek"
	DeepSeekBaseURL = "https://api.deepseek.com"
	AzureOpenAI     = "azureopenai"
	LocalAI         = "localai"
	AmazonBedrock   = "amazonbedrock"
	AmazonSageMaker = "AmazonSageMaker"
	Cohere          = "cohere"
	Google          = "google"
	GoogleVertexAI  = "googlevertexai"
	IBMWatsonxAI    = "ibmwatsonxai"
)

// EffectiveBackend returns the backend understood by the K8sGPT server.
// DeepSeek is served through K8sGPT's OpenAI-compatible client.
func EffectiveBackend(backend string) string {
	if backend == DeepSeek {
		return OpenAI
	}
	return backend
}

// EffectiveBaseURL returns the endpoint to configure on the K8sGPT server.
func EffectiveBaseURL(ai AISpec) string {
	if ai.BaseUrl != "" {
		return ai.BaseUrl
	}
	if ai.Backend == DeepSeek {
		return DeepSeekBaseURL
	}
	return ""
}

// K8sGPTStatus defines the observed state of K8sGPT
// show the current backend used
// +kubebuilder:printcolumn:name="Backend",type="string",JSONPath=".spec.ai.backend",description="The current backend used"
type K8sGPTStatus struct {
	// LastAnalysisError contains the latest Analyze RPC or AI backend error reported by K8sGPT.
	LastAnalysisError string `json:"lastAnalysisError,omitempty"`
	// LastAnalysisErrorTime is the time when LastAnalysisError was last updated.
	LastAnalysisErrorTime *metav1.Time `json:"lastAnalysisErrorTime,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// K8sGPT is the Schema for the k8sgpts API
type K8sGPT struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   K8sGPTSpec   `json:"spec,omitempty"`
	Status K8sGPTStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// K8sGPTList contains a list of K8sGPT
type K8sGPTList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []K8sGPT `json:"items"`
}

func init() {
	SchemeBuilder.Register(&K8sGPT{}, &K8sGPTList{})
}
