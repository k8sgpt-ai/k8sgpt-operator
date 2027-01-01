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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// MutationSpec identifies the object to remediate. It never carries the change
// itself: the operator derives that from live cluster state, so writing a
// Mutation cannot smuggle a change past the policy.
type MutationSpec struct {
	// ResourceGVK is the group/version of the target.
	ResourceGVK string                 `json:"resourceGVK,omitempty"`
	ResourceRef corev1.ObjectReference `json:"resource,omitempty"`
	ResultRef   corev1.ObjectReference `json:"result,omitempty"`
	// ApprovedPatchHash approves one exact change in Approve mode. Copy it from
	// status.patchHash; any other proposal needs a new approval.
	ApprovedPatchHash string `json:"approvedPatchHash,omitempty"`

	// Deprecated: no longer written or read.
	SimilarityScore string `json:"similarityScore,omitempty"`
	// Deprecated: no longer written or read. Full manifests can contain secrets.
	OriginConfiguration string `json:"originConfiguration,omitempty"`
	// Deprecated: no longer written or read.
	TargetConfiguration string `json:"targetConfiguration,omitempty"`
}

// MutationStatus is the audit record of a remediation. Only the operator writes it.
type MutationStatus struct {
	// Phase: 0 not started, 1 applying, 2 applied, 3 successful, 4 verifying,
	// 5 aborted, 6 proposed, 7 rolling back, 8 failed.
	Phase          AutoRemediationPhase `json:"phase,omitempty"`
	Message        string               `json:"message,omitempty"`
	PolicyDecision string               `json:"policyDecision,omitempty"`
	ChangedPaths   []string             `json:"changedPaths,omitempty"`
	AppliedAt      *metav1.Time         `json:"appliedAt,omitempty"`

	// Container is the container or init container with the failing image.
	Container string `json:"container,omitempty"`
	// FindingReason is the kubelet reason observed on a pod of the target.
	FindingReason string `json:"findingReason,omitempty"`
	// CurrentImage is the failing image, and the image a rollback restores.
	CurrentImage  string `json:"currentImage,omitempty"`
	ProposedImage string `json:"proposedImage,omitempty"`
	// ProposalSource says where the proposed image comes from.
	ProposalSource string `json:"proposalSource,omitempty"`
	// PatchHash identifies the exact proposed change, for approval.
	PatchHash string `json:"patchHash,omitempty"`
	// ManualOnly is set when the operator must not apply the proposal itself.
	ManualOnly string `json:"manualOnly,omitempty"`
	// Attempts counts the changes applied for CurrentImage.
	Attempts int `json:"attempts,omitempty"`
	// FailedImages were applied, did not become healthy and are not retried.
	FailedImages  []string     `json:"failedImages,omitempty"`
	NextAttemptAt *metav1.Time `json:"nextAttemptAt,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Kind",type="string",JSONPath=".spec.resource.kind"
// +kubebuilder:printcolumn:name="Target",type="string",JSONPath=".spec.resource.name"
// +kubebuilder:printcolumn:name="Proposed Image",type="string",JSONPath=".status.proposedImage"
// +kubebuilder:printcolumn:name="State",type="string",JSONPath=".status.message",description="Updates of the autoremediation phase"
// +kubebuilder:printcolumn:name="Patch Hash",type="string",JSONPath=".status.patchHash",priority=1
// Mutation is the Schema for the mutations API.
type Mutation struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              MutationSpec   `json:"spec,omitempty"`
	Status            MutationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// MutationList contains a list of Mutation.
type MutationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Mutation `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Mutation{}, &MutationList{})
}
