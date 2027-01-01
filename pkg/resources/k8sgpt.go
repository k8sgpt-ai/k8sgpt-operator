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
package resources

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	err "errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	v1 "k8s.io/api/rbac/v1"

	"github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/pkg/utils"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

// SyncOrDestroy enum create or destroy
type SyncOrDestroy int

const (
	SyncOp SyncOrDestroy = iota
	DestroyOp
)

const (
	dynamicRBACEnvVar                          = "K8SGPT_ENABLE_DYNAMIC_RBAC"
	defaultServiceAccountName                  = "k8sgpt"
	aiSecretChecksumAnnotation                 = "core.k8sgpt.ai/ai-secret-checksum"
	serviceAccountManagedAnnotationsAnnotation = "core.k8sgpt.ai/managed-service-account-annotations"

	azureWorkloadIdentityUseLabel             = "azure.workload.identity/use"
	azureWorkloadIdentityClientIDAnnotation   = "azure.workload.identity/client-id"
	azureWorkloadIdentityTenantIDAnnotation   = "azure.workload.identity/tenant-id"
	azureWorkloadIdentityTokenVolumeName      = azureWorkloadIdentityTokenFileName
	azureWorkloadIdentityTokenMountPath       = "/var/run/secrets/azure/tokens"
	azureWorkloadIdentityTokenFileName        = "azure-identity-token"
	azureWorkloadIdentityTokenFilePath        = azureWorkloadIdentityTokenMountPath + "/" + azureWorkloadIdentityTokenFileName
	azureWorkloadIdentityAudience             = "api://AzureADTokenExchange"
	azureWorkloadIdentityAPIType              = "AZURE_AD"
	azureWorkloadIdentityClientIDEnvVar       = "AZURE_CLIENT_ID"
	azureWorkloadIdentityTenantIDEnvVar       = "AZURE_TENANT_ID"
	azureWorkloadIdentityFederatedTokenEnvVar = "AZURE_FEDERATED_TOKEN_FILE"
	azureWorkloadIdentityAuthorityHostEnvVar  = "AZURE_AUTHORITY_HOST"
)

// managedServiceAccountAnnotationKeys returns a sorted, comma-separated list
// of the keys in annotations, excluding the operator's own tracking key.
func managedServiceAccountAnnotationKeys(annotations map[string]string) string {
	keys := make([]string, 0, len(annotations))
	for key := range annotations {
		if key == serviceAccountManagedAnnotationsAnnotation {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

// syncServiceAccountAnnotations merges the desired annotations into the
// existing ServiceAccount and removes the keys a previous sync set that are
// no longer desired. Annotations owned by other tools are left alone.
func syncServiceAccountAnnotations(exist, expect *corev1.ServiceAccount) {
	if exist.Annotations == nil {
		exist.Annotations = make(map[string]string)
	}

	if tracked, ok := exist.Annotations[serviceAccountManagedAnnotationsAnnotation]; ok {
		for _, key := range strings.Split(tracked, ",") {
			if key == "" {
				continue
			}
			if _, ok := expect.Annotations[key]; !ok {
				delete(exist.Annotations, key)
			}
		}
	}

	for key, value := range expect.Annotations {
		if key == serviceAccountManagedAnnotationsAnnotation {
			continue
		}
		exist.Annotations[key] = value
	}

	if keys := managedServiceAccountAnnotationKeys(expect.Annotations); keys != "" {
		exist.Annotations[serviceAccountManagedAnnotationsAnnotation] = keys
	} else {
		delete(exist.Annotations, serviceAccountManagedAnnotationsAnnotation)
	}
}

// azureWorkloadIdentity returns the Azure Workload Identity configuration when
// the Azure OpenAI backend is configured to use it.
func azureWorkloadIdentity(config v1alpha1.K8sGPT) *v1alpha1.AzureWorkloadIdentity {
	if config.Spec.AI == nil {
		return nil
	}
	return config.Spec.AI.AzureWorkloadIdentity
}

// azureWorkloadIdentityClientID resolves the client ID from the explicit
// workload identity configuration first, then from the ServiceAccount
// annotation. Supporting the annotation directly keeps the first slice useful
// even when users manage identity metadata outside the Azure-specific block.
func azureWorkloadIdentityClientID(config v1alpha1.K8sGPT) string {
	if workloadIdentity := azureWorkloadIdentity(config); workloadIdentity != nil {
		if clientID := strings.TrimSpace(workloadIdentity.ClientID); clientID != "" {
			return clientID
		}
	}
	return strings.TrimSpace(config.Spec.ServiceAccountAnnotations[azureWorkloadIdentityClientIDAnnotation])
}

func azureWorkloadIdentityTenantID(config v1alpha1.K8sGPT) string {
	if workloadIdentity := azureWorkloadIdentity(config); workloadIdentity != nil {
		if tenantID := strings.TrimSpace(workloadIdentity.TenantID); tenantID != "" {
			return tenantID
		}
	}
	return strings.TrimSpace(config.Spec.ServiceAccountAnnotations[azureWorkloadIdentityTenantIDAnnotation])
}

// azureWorkloadIdentityEnabled reports whether Azure Workload Identity should
// be rendered. The block may be enabled explicitly, inferred from its fields,
// or inferred from the standard client-id ServiceAccount annotation. The
// annotation is only inferred when no ai.secret is set, so configurations that
// authenticate with a secret keep working when the annotation is present.
func azureWorkloadIdentityEnabled(config v1alpha1.K8sGPT) bool {
	if config.Spec.AI == nil {
		return false
	}

	if workloadIdentity := config.Spec.AI.AzureWorkloadIdentity; workloadIdentity != nil {
		if workloadIdentity.Enabled != nil {
			return *workloadIdentity.Enabled
		}
		if strings.TrimSpace(workloadIdentity.ClientID) != "" ||
			strings.TrimSpace(workloadIdentity.TenantID) != "" {
			return true
		}
	}

	return config.Spec.AI.Backend == v1alpha1.AzureOpenAI &&
		config.Spec.AI.Secret == nil &&
		azureWorkloadIdentityClientID(config) != ""
}

func validateAzureWorkloadIdentity(config v1alpha1.K8sGPT) error {
	if !azureWorkloadIdentityEnabled(config) {
		return nil
	}

	ai := config.Spec.AI
	if ai == nil || ai.Backend != v1alpha1.AzureOpenAI {
		return fmt.Errorf("azureWorkloadIdentity is supported only by azureopenai provider")
	}
	if ai.Secret != nil {
		return fmt.Errorf("azureWorkloadIdentity cannot be combined with ai.secret")
	}
	if azureWorkloadIdentityClientID(config) == "" {
		return fmt.Errorf("azureWorkloadIdentity requires clientId or the %s service account annotation", azureWorkloadIdentityClientIDAnnotation)
	}
	if ai.AzureAPIType != "" && ai.AzureAPIType != azureWorkloadIdentityAPIType {
		return fmt.Errorf("azureWorkloadIdentity requires azureAPIType %s", azureWorkloadIdentityAPIType)
	}

	return nil
}

func setEnvVar(container *corev1.Container, name, value string) {
	for i := range container.Env {
		if container.Env[i].Name == name {
			container.Env[i].Value = value
			container.Env[i].ValueFrom = nil
			return
		}
	}
	container.Env = append(container.Env, corev1.EnvVar{Name: name, Value: value})
}

func addAzureWorkloadIdentityVolume(deployment *appsv1.Deployment) {
	container := &deployment.Spec.Template.Spec.Containers[0]
	container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
		Name:      azureWorkloadIdentityTokenVolumeName,
		MountPath: azureWorkloadIdentityTokenMountPath,
		ReadOnly:  true,
	})
	deployment.Spec.Template.Spec.Volumes = append(deployment.Spec.Template.Spec.Volumes, corev1.Volume{
		Name: azureWorkloadIdentityTokenVolumeName,
		VolumeSource: corev1.VolumeSource{
			Projected: &corev1.ProjectedVolumeSource{
				Sources: []corev1.VolumeProjection{
					{
						ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
							Audience:          azureWorkloadIdentityAudience,
							ExpirationSeconds: ptr.To[int64](3600),
							Path:              azureWorkloadIdentityTokenFileName,
						},
					},
				},
			},
		},
	})
}

// dynamicRBACEnabled returns true when dynamic RBAC resources should be
// created by the operator.  This is the default behaviour; set the env var
// to "false" (or "0") to disable it and rely on static Helm-managed RBAC
// instead.
func dynamicRBACEnabled() bool {
	value, exists := os.LookupEnv(dynamicRBACEnvVar)
	if !exists {
		return true
	}
	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return true
	}
	return enabled
}

// calculateSecretChecksum computes a deterministic SHA-256 checksum of all data
// in a Secret. This is used to trigger Deployment rollouts when Secret data changes.
// Uses JSON encoding for deterministic serialization.
// Returns empty string if the Secret is nil or has no data.
func calculateSecretChecksum(secret *corev1.Secret) (string, error) {
	if secret == nil || len(secret.Data) == 0 {
		return "", nil
	}

	// json.Marshal provides deterministic encoding with sorted keys
	data, err := json.Marshal(secret.Data)
	if err != nil {
		return "", err
	}

	checksum := sha256.Sum256(data)
	return hex.EncodeToString(checksum[:]), nil
}

// addSecretAsEnvToDeployment reads the referenced Secret and adds the given key
// as a secretKeyRef environment variable on the deployment.
//
// The Secret is read through a client.Reader rather than the manager's cached
// client so that the read does not lazily start a cluster-scoped Secrets
// informer: on installs where the operator ServiceAccount cannot list Secrets
// cluster-wide, a cached Get blocks forever waiting for the informer cache to
// sync (see k8sgpt-ai/k8sgpt-operator#876).
func addSecretAsEnvToDeployment(secretName string, secretKey string,
	config v1alpha1.K8sGPT, c client.Reader,
	deployment *appsv1.Deployment) error {
	secret := &corev1.Secret{}
	er := c.Get(context.Background(), types.NamespacedName{Name: secretName,
		Namespace: config.Namespace}, secret)
	if er != nil {
		return err.New("secret does not exist, cannot add to env of deployment")
	}
	envVar := corev1.EnvVar{
		Name: secretKey,
		ValueFrom: &corev1.EnvVarSource{
			SecretKeyRef: &corev1.SecretKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{
					Name: secretName,
				},
				Key: secretKey,
			},
		},
	}
	deployment.Spec.Template.Spec.Containers[0].Env = append(
		deployment.Spec.Template.Spec.Containers[0].Env, envVar,
	)
	return nil
}

// GetServiceAccount Create ServiceAccount for K8sGPT
func GetServiceAccount(config v1alpha1.K8sGPT, serviceAccountName string) (*corev1.ServiceAccount, error) {
	if err := validateAzureWorkloadIdentity(config); err != nil {
		return nil, err
	}

	serviceAccount := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      serviceAccountName,
			Namespace: config.Namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:               config.Kind,
					Name:               config.Name,
					UID:                config.UID,
					APIVersion:         config.APIVersion,
					BlockOwnerDeletion: utils.PtrBool(true),
					Controller:         utils.PtrBool(true),
				},
			},
			Annotations: make(map[string]string),
		},
	}

	for key, value := range config.Spec.ServiceAccountAnnotations {
		serviceAccount.ObjectMeta.Annotations[key] = value
	}

	if config.Spec.ExtraOptions != nil {
		if config.Spec.ExtraOptions.ServiceAccountIRSA != "" {
			serviceAccount.ObjectMeta.Annotations["eks.amazonaws.com/role-arn"] = config.Spec.ExtraOptions.ServiceAccountIRSA
		}
	}

	if azureWorkloadIdentityEnabled(config) {
		serviceAccount.ObjectMeta.Annotations[azureWorkloadIdentityClientIDAnnotation] = azureWorkloadIdentityClientID(config)
		if tenantID := azureWorkloadIdentityTenantID(config); tenantID != "" {
			serviceAccount.ObjectMeta.Annotations[azureWorkloadIdentityTenantIDAnnotation] = tenantID
		}
	}

	if len(serviceAccount.Annotations) > 0 {
		serviceAccount.Annotations[serviceAccountManagedAnnotationsAnnotation] = managedServiceAccountAnnotationKeys(serviceAccount.Annotations)
	}

	return serviceAccount, nil
}

// GetService Create service for K8sGPT
func GetService(config v1alpha1.K8sGPT) (*corev1.Service, error) {
	// Create service
	service := corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      config.Name,
			Namespace: config.Namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:               config.Kind,
					Name:               config.Name,
					UID:                config.UID,
					APIVersion:         config.APIVersion,
					BlockOwnerDeletion: utils.PtrBool(true),
					Controller:         utils.PtrBool(true),
				},
			},
		},
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"app": config.Name,
			},
			Ports: []corev1.ServicePort{
				{
					Port: 8080,
				},
			},
		},
	}

	return &service, nil
}

func GetClusterRoleBinding(config v1alpha1.K8sGPT, serviceAccountName string,
	crbName string, clusterRoleName string) (*v1.ClusterRoleBinding, error) {
	clusterRoleBinding := &v1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name: crbName,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:               config.Kind,
					Name:               config.Name,
					UID:                config.UID,
					APIVersion:         config.APIVersion,
					BlockOwnerDeletion: utils.PtrBool(true),
					Controller:         utils.PtrBool(true),
				},
			},
		},
		Subjects: []v1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      serviceAccountName,
				Namespace: config.Namespace,
			},
		},
		RoleRef: v1.RoleRef{
			Kind: "ClusterRole",
			Name: clusterRoleName,
		},
	}
	return clusterRoleBinding, nil
}

// GetClusterRole Create ClusterRole for K8sGPT
func GetClusterRole(config v1alpha1.K8sGPT, serviceAccountName string) (*v1.ClusterRole, error) {
	clusterRole := &v1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{
			Name: fmt.Sprintf("%s-clusterrole", serviceAccountName),
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:               config.Kind,
					Name:               config.Name,
					UID:                config.UID,
					APIVersion:         config.APIVersion,
					BlockOwnerDeletion: utils.PtrBool(true),
					Controller:         utils.PtrBool(true),
				},
			},
		},
		Rules: []v1.PolicyRule{
			{
				APIGroups: []string{""},
				Resources: []string{"pods", "services", "secrets", "endpoints", "nodes", "configmaps", "namespaces"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"persistentvolumeclaims"},
				Verbs:     []string{"list"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"events"},
				Verbs:     []string{"list"},
			},
			{
				APIGroups: []string{"apps"},
				Resources: []string{"deployments", "replicasets", "statefulsets", "daemonsets", "replicationcontrollers"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"batch"},
				Resources: []string{"cronjobs", "jobs"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"autoscaling"},
				Resources: []string{"horizontalpodautoscalers"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"networking.k8s.io"},
				Resources: []string{"ingresses", "networkpolicies"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"admissionregistration.k8s.io"},
				Resources: []string{"validatingwebhookconfigurations", "mutatingwebhookconfigurations"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"policy"},
				Resources: []string{"poddisruptionbudgets"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"storage.k8s.io"},
				Resources: []string{"storageclasses"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{"gateway.networking.k8s.io"},
				Resources: []string{"gatewayclasses", "gateways", "httproutes"},
				Verbs:     []string{"get", "list", "watch"},
			},
			{
				APIGroups: []string{""},
				Resources: []string{"pods/log"},
				Verbs:     []string{"get", "list", "watch"},
			},
		},
	}
	return clusterRole, nil
}

// buildK8sGPTArgs builds the command-line arguments for the k8sgpt serve command
func buildK8sGPTArgs(config v1alpha1.K8sGPT) []string {
	args := []string{"serve"}

	// Note: Filters are passed via the gRPC API when analysis is requested,
	// not as command-line arguments to the serve command.
	// See pkg/client/analysis.go where filters are included in the AnalyzeRequest.

	return args
}

// ImageTag returns the tag of the K8sGPT image the operator deploys:
// spec.version, or "latest" when spec.version is not set.
func ImageTag(config v1alpha1.K8sGPT) string {
	if config.Spec.Version == "" {
		return "latest"
	}
	return config.Spec.Version
}

// GetDeployment Create deployment with the latest K8sGPT image
//
// secretReader is used for every Secret lookup. Callers should pass the
// manager's APIReader (an uncached reader) so that reading the AI Secret does
// not start a cluster-scoped Secrets informer, which never syncs - and thus
// hangs the reconcile - when the operator ServiceAccount lacks cluster-wide
// Secrets list permission (see k8sgpt-ai/k8sgpt-operator#876). A client.Client
// also satisfies client.Reader, so existing callers keep working.
func GetDeployment(config v1alpha1.K8sGPT, outOfClusterMode bool, secretReader client.Reader,
	serviceAccountName string) (*appsv1.Deployment, error) {

	if err := validateAzureWorkloadIdentity(config); err != nil {
		return &appsv1.Deployment{}, err
	}

	// Create deployment
	image := config.Spec.Repository + ":" + ImageTag(config)
	backend := v1alpha1.EffectiveBackend(config.Spec.AI.Backend)
	baseURL := v1alpha1.EffectiveBaseURL(*config.Spec.AI)
	replicas := int32(1)

	// Merge default labels with custom pod labels
	podLabels := map[string]string{
		"app": config.Name,
	}
	if config.Spec.PodLabels != nil {
		for k, v := range config.Spec.PodLabels {
			podLabels[k] = v
		}
	}
	if azureWorkloadIdentityEnabled(config) {
		podLabels[azureWorkloadIdentityUseLabel] = "true"
	}

	// Create pod annotations if specified
	podAnnotations := make(map[string]string)
	if config.Spec.PodAnnotations != nil {
		for k, v := range config.Spec.PodAnnotations {
			podAnnotations[k] = v
		}
	}

	// Add AI Secret checksum annotation to trigger rolling update on Secret changes
	// This annotation is operator-controlled and overwrites any user-provided value
	if config.Spec.AI.Secret != nil && config.Spec.AI.Secret.Name != "" {
		secret := &corev1.Secret{}
		if err := secretReader.Get(context.Background(), types.NamespacedName{
			Name:      config.Spec.AI.Secret.Name,
			Namespace: config.Namespace,
		}, secret); err != nil {
			return nil, fmt.Errorf("failed to get AI Secret %s/%s: %w", config.Namespace, config.Spec.AI.Secret.Name, err)
		}

		checksum, err := calculateSecretChecksum(secret)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate Secret checksum: %w", err)
		}

		if checksum != "" {
			podAnnotations[aiSecretChecksumAnnotation] = checksum
		}
	}

	// Merge default labels with custom deployment labels
	deploymentLabels := map[string]string{
		"app": config.Name,
	}
	if config.Spec.DeploymentLabels != nil {
		for k, v := range config.Spec.DeploymentLabels {
			deploymentLabels[k] = v
		}
	}

	// Create deployment annotations if specified
	deploymentAnnotations := make(map[string]string)
	if config.Spec.DeploymentAnnotations != nil {
		for k, v := range config.Spec.DeploymentAnnotations {
			deploymentAnnotations[k] = v
		}
	}

	// Secrets for pulling the K8sGPT image from a private registry. They are set
	// on the pod, so they apply whichever ServiceAccount the pod runs with.
	var imagePullSecrets []corev1.LocalObjectReference
	for _, secret := range config.Spec.ImagePullSecrets {
		imagePullSecrets = append(imagePullSecrets, corev1.LocalObjectReference{Name: secret.Name})
	}

	deployment := appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:        config.Name,
			Namespace:   config.Namespace,
			Labels:      deploymentLabels,
			Annotations: deploymentAnnotations,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:               config.Kind,
					Name:               config.Name,
					UID:                config.UID,
					APIVersion:         config.APIVersion,
					BlockOwnerDeletion: utils.PtrBool(true),
					Controller:         utils.PtrBool(true),
				},
			},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app": config.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels:      podLabels,
					Annotations: podAnnotations,
				},
				Spec: corev1.PodSpec{
					ServiceAccountName: serviceAccountName,
					ImagePullSecrets:   imagePullSecrets,
					Containers: []corev1.Container{
						{
							Name:            "k8sgpt",
							ImagePullPolicy: config.Spec.ImagePullPolicy,
							Image:           image,
							Args:            buildK8sGPTArgs(config),
							Env: []corev1.EnvVar{
								{
									Name:  "K8SGPT_MODEL",
									Value: config.Spec.AI.Model,
								},
								{
									Name:  "K8SGPT_BACKEND",
									Value: backend,
								},
								{
									Name:  "K8SGPT_MAX_TOKENS",
									Value: config.Spec.AI.MaxTokens,
								},
								{
									Name:  "K8SGPT_TOP_K",
									Value: config.Spec.AI.Topk,
								},
								{
									Name:  "XDG_CONFIG_HOME",
									Value: "/k8sgpt-data/.config",
								},
								{
									Name:  "XDG_CACHE_HOME",
									Value: "/k8sgpt-data/.cache",
								},
								// Anthropic/Claude models reject requests with both temperature
								// and top_p set. k8sgpt defaults top_p to 1.0 when unset.
								// Setting K8SGPT_TOP_P=0 causes the go-openai library to omit
								// top_p from the JSON payload (float32 zero + omitempty).
								{
									Name:  "K8SGPT_TOP_P",
									Value: "0",
								},
							},
							Ports: []corev1.ContainerPort{
								{
									ContainerPort: 8080,
								},
							},
							Resources: corev1.ResourceRequirements{
								Limits: corev1.ResourceList{
									corev1.ResourceCPU: func() resource.Quantity {
										if config.Spec.Resources != nil {
											if config.Spec.Resources.Limits != nil {
												if cpuLimit, exists := config.Spec.Resources.Limits["cpu"]; exists {
													return cpuLimit
												}
											}
										}
										return resource.MustParse("1")
									}(),
									corev1.ResourceMemory: func() resource.Quantity {
										if config.Spec.Resources != nil {
											if config.Spec.Resources.Limits != nil {
												if memLimit, exists := config.Spec.Resources.Limits["memory"]; exists {
													return memLimit
												}
											}
										}
										return resource.MustParse("512Mi")
									}(),
								},
								Requests: corev1.ResourceList{
									corev1.ResourceCPU: func() resource.Quantity {
										if config.Spec.Resources != nil {
											if config.Spec.Resources.Requests != nil {
												if cpuRequest, exists := config.Spec.Resources.Requests["cpu"]; exists {
													return cpuRequest
												}
											}
										}
										return resource.MustParse("0.2")
									}(),
									corev1.ResourceMemory: func() resource.Quantity {
										if config.Spec.Resources != nil {
											if config.Spec.Resources.Requests != nil {
												if memRequest, exists := config.Spec.Resources.Requests["memory"]; exists {
													return memRequest
												}
											}
										}
										return resource.MustParse("256Mi")
									}(),
								},
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									MountPath: "/k8sgpt-data",
									Name:      "k8sgpt-vol",
								},
							},
							SecurityContext: config.Spec.ContainerSecurityContext,
						},
					},
					Volumes: []corev1.Volume{
						{
							VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
							Name:         "k8sgpt-vol",
						},
					},
					NodeSelector:    config.Spec.NodeSelector,
					Tolerations:     config.Spec.Tolerations,
					SecurityContext: config.Spec.SecurityContext,
				},
			},
		},
	}
	if outOfClusterMode {
		// Keep the service account for cloud workload identity providers. The
		// K8sGPT pod needs its projected token even though it talks to an
		// external cluster through a kubeconfig.
		needsServiceAccount := azureWorkloadIdentityEnabled(config) ||
			(config.Spec.AI.Backend == v1alpha1.AmazonBedrock &&
				config.Spec.ExtraOptions != nil &&
				config.Spec.ExtraOptions.ServiceAccountIRSA != "")

		if !needsServiceAccount {
			// No need of ServiceAccount since the Deployment will use
			// a kubeconfig pointing to an external cluster.
			deployment.Spec.Template.Spec.ServiceAccountName = ""
			deployment.Spec.Template.Spec.AutomountServiceAccountToken = ptr.To(false)
		}

		kubeconfigPath := fmt.Sprintf("/tmp/%s", config.Name)

		deployment.Spec.Template.Spec.Containers[0].Args = append(deployment.Spec.Template.Spec.Containers[0].Args, fmt.Sprintf("--kubeconfig=%s/kubeconfig", kubeconfigPath))
		deployment.Spec.Template.Spec.Containers[0].VolumeMounts = append(deployment.Spec.Template.Spec.Containers[0].VolumeMounts, corev1.VolumeMount{
			Name:      "kubeconfig",
			ReadOnly:  true,
			MountPath: kubeconfigPath,
		})
		deployment.Spec.Template.Spec.Volumes = append(deployment.Spec.Template.Spec.Volumes, corev1.Volume{
			Name: "kubeconfig",
			VolumeSource: corev1.VolumeSource{
				Secret: &corev1.SecretVolumeSource{
					SecretName: config.Spec.Kubeconfig.Name,
					Items: []corev1.KeyToPath{
						{
							Key:  config.Spec.Kubeconfig.Key,
							Path: "kubeconfig",
						},
					},
				},
			},
		})
	}
	// This check is necessary for the simple OpenAI journey, let's keep it here and guard from breaking other types of backend
	if config.Spec.AI.Secret != nil && config.Spec.AI.Backend != v1alpha1.AmazonBedrock {
		password := corev1.EnvVar{
			Name: "K8SGPT_PASSWORD",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: config.Spec.AI.Secret.Name,
					},
					Key: config.Spec.AI.Secret.Key,
				},
			},
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, password,
		)
	}
	if config.Spec.RemoteCache != nil {

		// check to see if key/value exists
		addRemoteCacheEnvVar := func(name, key string) {
			envVar := corev1.EnvVar{
				Name: name,
				ValueFrom: &corev1.EnvVarSource{
					SecretKeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: config.Spec.RemoteCache.Credentials.Name,
						},
						Key: key,
					},
				},
			}
			deployment.Spec.Template.Spec.Containers[0].Env = append(
				deployment.Spec.Template.Spec.Containers[0].Env, envVar,
			)
		}
		if config.Spec.RemoteCache.Azure != nil {
			addRemoteCacheEnvVar("AZURE_CLIENT_ID", "azure_client_id")
			addRemoteCacheEnvVar("AZURE_TENANT_ID", "azure_tenant_id")
			// With workload identity the Azure SDK signs in with the identity's
			// client ID first and stops at the first credential that has a
			// secret, so the cache could then no longer use the identity.
			if !azureWorkloadIdentityEnabled(config) {
				addRemoteCacheEnvVar("AZURE_CLIENT_SECRET", "azure_client_secret")
			}
		} else if config.Spec.RemoteCache.S3 != nil {
			addRemoteCacheEnvVar("AWS_ACCESS_KEY_ID", "aws_access_key_id")
			addRemoteCacheEnvVar("AWS_SECRET_ACCESS_KEY", "aws_secret_access_key")
		}
	}

	// Add provider ID if in ai spec
	if config.Spec.AI.ProviderId != "" {
		providerId := corev1.EnvVar{
			Name:  "K8SGPT_PROVIDER_ID",
			Value: config.Spec.AI.ProviderId,
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, providerId,
		)
	}

	if baseURL != "" {
		baseUrl := corev1.EnvVar{
			Name:  "K8SGPT_BASEURL",
			Value: baseURL,
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, baseUrl,
		)
	}

	// Configure the k8sgpt deployment resource if required
	if config.Spec.Resources != nil {
		deployment.Spec.Template.Spec.Containers[0].Resources = *config.Spec.Resources
	}
	// Engine is required only when azureopenai is the ai backend
	if config.Spec.AI.Engine != "" && config.Spec.AI.Backend == v1alpha1.AzureOpenAI {
		engine := corev1.EnvVar{
			Name:  "K8SGPT_ENGINE",
			Value: config.Spec.AI.Engine,
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, engine,
		)
	} else if config.Spec.AI.Engine != "" && config.Spec.AI.Backend != v1alpha1.AzureOpenAI {
		return &appsv1.Deployment{}, err.New("engine is supported only by azureopenai provider")
	}

	// Add Azure API Type if using Azure OpenAI
	if config.Spec.AI.AzureAPIType != "" && config.Spec.AI.Backend == v1alpha1.AzureOpenAI {
		apiType := corev1.EnvVar{
			Name:  "K8SGPT_AZURE_API_TYPE",
			Value: config.Spec.AI.AzureAPIType,
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, apiType,
		)
	} else if config.Spec.AI.AzureAPIType != "" && config.Spec.AI.Backend != v1alpha1.AzureOpenAI {
		return &appsv1.Deployment{}, err.New("azureAPIType is supported only by azureopenai provider")
	}

	if azureWorkloadIdentityEnabled(config) {
		container := &deployment.Spec.Template.Spec.Containers[0]

		// The Azure Identity SDKs read these standard variables. Setting them
		// explicitly also makes the deployment work on clusters where the
		// workload identity webhook is not installed.
		setEnvVar(container, azureWorkloadIdentityClientIDEnvVar, azureWorkloadIdentityClientID(config))
		if tenantID := azureWorkloadIdentityTenantID(config); tenantID != "" {
			setEnvVar(container, azureWorkloadIdentityTenantIDEnvVar, tenantID)
		}
		setEnvVar(container, azureWorkloadIdentityFederatedTokenEnvVar, azureWorkloadIdentityTokenFilePath)

		// The k8sgpt Azure OpenAI client requires the AZURE_AD API type to send
		// the federated token as a Bearer token.
		if config.Spec.AI.AzureAPIType == "" {
			setEnvVar(container, "K8SGPT_AZURE_API_TYPE", azureWorkloadIdentityAPIType)
		}

		addAzureWorkloadIdentityVolume(&deployment)
	}

	// Add Custom Headers if specified
	if config.Spec.AI.CustomHeaders != "" {
		customHeaders := corev1.EnvVar{
			Name:  "K8SGPT_CUSTOM_HEADERS",
			Value: config.Spec.AI.CustomHeaders,
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, customHeaders,
		)
	}

	// Configure ProxyEndpoint env variable
	if config.Spec.AI.ProxyEndpoint != "" {
		proxyEndpoint := corev1.EnvVar{
			Name:  "K8SGPT_PROXY_ENDPOINT",
			Value: config.Spec.AI.ProxyEndpoint,
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, proxyEndpoint,
		)
	}

	// Add checks for amazonbedrock
	if config.Spec.AI.Backend == v1alpha1.AmazonBedrock {
		if config.Spec.AI.Secret != nil {
			if err := addSecretAsEnvToDeployment(config.Spec.AI.Secret.Name, "AWS_ACCESS_KEY_ID", config, secretReader, &deployment); err != nil {
				return &appsv1.Deployment{}, err
			}
			if err := addSecretAsEnvToDeployment(config.Spec.AI.Secret.Name, "AWS_SECRET_ACCESS_KEY", config, secretReader, &deployment); err != nil {
				return &appsv1.Deployment{}, err
			}
		}
		if config.Spec.AI.Region == "" {
			return &appsv1.Deployment{}, err.New("default region is required for amazonbedrock backend")
		}
		deployment.Spec.Template.Spec.Containers[0].Env = append(
			deployment.Spec.Template.Spec.Containers[0].Env, corev1.EnvVar{
				Name:  "AWS_DEFAULT_REGION",
				Value: config.Spec.AI.Region,
			},
		)
	}
	// Add checks for googlevertexai
	if config.Spec.AI.Backend == v1alpha1.GoogleVertexAI {
		if config.Spec.AI.Region != "" {
			deployment.Spec.Template.Spec.Containers[0].Env = append(
				deployment.Spec.Template.Spec.Containers[0].Env, corev1.EnvVar{
					Name:  "K8SGPT_PROVIDER_REGION",
					Value: config.Spec.AI.Region,
				},
			)
		}
	}
	// Add checks for ibmwatsonxai
	if config.Spec.AI.Backend == v1alpha1.IBMWatsonxAI {
		if config.Spec.AI.Secret != nil {
			if err := addSecretAsEnvToDeployment(config.Spec.AI.Secret.Name, "K8SGPT_PROVIDER_ID", config, secretReader, &deployment); err != nil {
				return &appsv1.Deployment{}, err
			}
		}
	}
	return &deployment, nil
}

// dynamicServiceAccountName returns the name of the ServiceAccount that all K8sGPTs in a namespace use.
func dynamicServiceAccountName(config v1alpha1.K8sGPT) string {
	return fmt.Sprintf("k8sgpt-%s", config.Namespace)
}

// sharesRBAC reports whether another K8sGPT in the namespace still needs the ServiceAccount, the
// ClusterRole and the ClusterRoleBinding. If they are deleted and created again, the ServiceAccount
// has a new UID, and the API server rejects the tokens of the pods that are already running.
func sharesRBAC(ctx context.Context, c client.Client, config v1alpha1.K8sGPT) (bool, error) {
	var k8sgpts v1alpha1.K8sGPTList
	if err := c.List(ctx, &k8sgpts, client.InNamespace(config.Namespace)); err != nil {
		return false, err
	}
	for _, other := range k8sgpts.Items {
		if other.Name != config.Name && other.DeletionTimestamp.IsZero() {
			return true, nil
		}
	}
	return false, nil
}

// disownServiceAccount removes the owner reference to config from the shared ServiceAccount.
// Otherwise the garbage collector deletes it together with the K8sGPT that created it.
func disownServiceAccount(ctx context.Context, c client.Client, config v1alpha1.K8sGPT) error {
	serviceAccount := &corev1.ServiceAccount{}
	key := client.ObjectKey{Namespace: config.Namespace, Name: dynamicServiceAccountName(config)}
	if err := c.Get(ctx, key, serviceAccount); err != nil {
		return client.IgnoreNotFound(err)
	}
	before := serviceAccount.DeepCopy()
	serviceAccount.OwnerReferences = slices.DeleteFunc(serviceAccount.OwnerReferences, func(owner metav1.OwnerReference) bool {
		return owner.UID == config.UID
	})
	return c.Patch(ctx, serviceAccount, client.MergeFrom(before))
}

// Sync creates or destroys the resources managed for a K8sGPT config.
//
// apiReader is used for all Secret reads (see GetDeployment): pass the
// manager's APIReader so that a reconcile never depends on a cluster-wide
// Secrets informer syncing. When nil, the cached client is used as a
// fallback, preserving the previous behaviour for callers that do not
// supply a reader (e.g. unit tests).
func Sync(ctx context.Context, c client.Client, apiReader client.Reader,
	config v1alpha1.K8sGPT, i SyncOrDestroy) error {
	secretReader := apiReader
	if secretReader == nil {
		secretReader = c
	}

	var objs []client.Object
	outOfClusterMode := config.Spec.Kubeconfig != nil
	useDynamicRBAC := dynamicRBACEnabled()
	if useDynamicRBAC && i == DestroyOp {
		shared, er := sharesRBAC(ctx, c, config)
		if er != nil {
			return er
		}
		if shared {
			useDynamicRBAC = false
			if er := disownServiceAccount(ctx, c, config); er != nil {
				return er
			}
		}
	}
	serviceAccountName := defaultServiceAccountName
	var (
		clusterRoleName        string
		clusterRoleNameBinding string
	)

	if useDynamicRBAC {
		serviceAccountName = dynamicServiceAccountName(config)
		clusterRoleName = fmt.Sprintf("%s-clusterrole", serviceAccountName)
		clusterRoleNameBinding = fmt.Sprintf("%s-binding", clusterRoleName)

		sa, er := GetServiceAccount(config, serviceAccountName)
		if er != nil {
			return er
		}

		objs = append(objs, sa)
	}

	svc, er := GetService(config)
	if er != nil {
		return er
	}

	objs = append(objs, svc)

	// Build the Deployment before entering the sync/destroy loop so that any
	// Secret validation happens before any resource is mutated (SyncOp) or so
	// that a minimal stub is ready for deletion (DestroyOp).
	if i == SyncOp {
		deployment, er := GetDeployment(config, outOfClusterMode, secretReader, serviceAccountName)
		if er != nil {
			return er
		}
		objs = append(objs, deployment)
	} else {
		// Only Name and Namespace are required for c.Delete().
		objs = append(objs, &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      config.Name,
				Namespace: config.Namespace,
			},
		})
	}

	if useDynamicRBAC {
		clusterRole, er := GetClusterRole(config, serviceAccountName)
		if er != nil {
			return er
		}

		objs = append(objs, clusterRole)

		clusterRoleBinding, err := GetClusterRoleBinding(config, serviceAccountName, clusterRoleNameBinding, clusterRoleName)
		if err != nil {
			return err
		}
		objs = append(objs, clusterRoleBinding)
	}

	// for each object, create or destroy
	for _, obj := range objs {
		switch i {
		case SyncOp:
			err := doSync(ctx, c, obj)
			if err != nil {
				// If the object already exists, ignore the error
				if !errors.IsAlreadyExists(err) {
					return err
				}
			}
		case DestroyOp:
			err := c.Delete(ctx, obj)
			if err != nil {
				// if the object is not found, ignore the error
				if !errors.IsNotFound(err) {
					return err
				}
			}
		}
	}

	return nil
}

func doSync(ctx context.Context, clt client.Client, obj client.Object) error {
	var mutateFn controllerutil.MutateFn
	switch expect := obj.(type) {
	case *appsv1.Deployment:
		exist := &appsv1.Deployment{}
		err := clt.Get(context.Background(), client.ObjectKeyFromObject(obj), exist)
		if err != nil && !errors.IsNotFound(err) {
			return err
		} else if err == nil {
			mutateFn = func() error {
				exist.Spec = expect.Spec
				return nil
			}
			obj = exist
		}
	case *corev1.Service:
		exist := &corev1.Service{}
		err := clt.Get(context.Background(), client.ObjectKeyFromObject(obj), exist)
		if err != nil && !errors.IsNotFound(err) {
			return err
		} else if err == nil {
			mutateFn = func() error {
				exist.Spec = expect.Spec
				return nil
			}
			obj = exist
		}
	case *corev1.ServiceAccount:
		exist := &corev1.ServiceAccount{}
		err := clt.Get(context.Background(), client.ObjectKeyFromObject(obj), exist)
		if err != nil && !errors.IsNotFound(err) {
			return err
		} else if err == nil {
			mutateFn = func() error {
				syncServiceAccountAnnotations(exist, expect)
				return nil
			}
			obj = exist
		}
	}
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		_, err := controllerutil.CreateOrPatch(ctx, clt, obj, mutateFn)
		return err
	})
}
