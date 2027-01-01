package types

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// EligibleResource is an object that may be remediated, and a finding about it.
type EligibleResource struct {
	ResultRef corev1.ObjectReference
	ObjectRef corev1.ObjectReference
	GVK       string
	Object    *unstructured.Unstructured
}
