// Package remediation derives a container image repair from live cluster state.
// It finds the failing container, collects images known to exist, and lets the
// model choose between them only when the cluster does not already answer.
package remediation

import (
	"context"
	"fmt"
	"strings"

	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/remediation/policy"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Cause narrows down why an image could not be pulled.
type Cause string

const (
	CauseUnknown Cause = "unknown"
	// CauseReference means the image reference itself is wrong.
	CauseReference Cause = "reference"
	// CauseAccess and CauseRegistry are not fixed by another image.
	CauseAccess   Cause = "access"
	CauseRegistry Cause = "registry"
)

// Finding is one container of the target whose current image cannot be pulled.
type Finding struct {
	Container string
	Image     string
	Reason    string
	Message   string
	Cause     Cause
}

// Diagnose reports the containers of target that fail to pull the image the
// target currently specifies. Pods of older revisions are ignored.
func Diagnose(ctx context.Context, reader client.Reader, target *unstructured.Unstructured) ([]Finding, error) {
	spec, err := podSpecOf(target)
	if err != nil {
		return nil, err
	}
	pods, err := ownedPods(ctx, reader, target)
	if err != nil {
		return nil, err
	}
	found := map[string]Finding{}
	for i := range pods {
		pod := &pods[i]
		if !pod.DeletionTimestamp.IsZero() {
			continue
		}
		statuses := append(append([]corev1.ContainerStatus{}, pod.Status.InitContainerStatuses...), pod.Status.ContainerStatuses...)
		for _, status := range statuses {
			waiting := status.State.Waiting
			if waiting == nil || !isImagePullReason(waiting.Reason) {
				continue
			}
			current := containerImage(spec, status.Name)
			if current == "" || containerImage(&pod.Spec, status.Name) != current {
				continue
			}
			finding := Finding{Container: status.Name, Image: current, Reason: waiting.Reason, Message: waiting.Message, Cause: causeOf(waiting.Reason, waiting.Message)}
			// The back-off message often omits the cause, so keep the most specific one.
			if previous, ok := found[status.Name]; !ok || previous.Cause == CauseUnknown {
				found[status.Name] = finding
			}
		}
	}
	// Report in the order of the pod spec, so the result is stable.
	var findings []Finding
	for _, name := range containerNames(spec) {
		if finding, ok := found[name]; ok {
			findings = append(findings, finding)
		}
	}
	return findings, nil
}

func isImagePullReason(reason string) bool {
	switch reason {
	case "ErrImagePull", "ImagePullBackOff", "InvalidImageName":
		return true
	}
	return false
}

func causeOf(reason, message string) Cause {
	if reason == "InvalidImageName" {
		return CauseReference
	}
	message = strings.ToLower(message)
	has := func(parts ...string) bool {
		for _, part := range parts {
			if strings.Contains(message, part) {
				return true
			}
		}
		return false
	}
	switch {
	case has("toomanyrequests", "too many requests", "i/o timeout", "no such host", "connection refused", "tls:", "x509", "deadline exceeded", "server error", "service unavailable"):
		return CauseRegistry
	// Docker Hub answers this for repositories that do not exist, too.
	case has("repository does not exist", "not found", "manifest unknown", "name unknown", "invalid reference"):
		return CauseReference
	case has("unauthorized", "forbidden", "denied", "authentication required", "no basic auth"):
		return CauseAccess
	}
	return CauseUnknown
}

// Healthy reports whether target runs image in container everywhere it should.
// failed is true when it demonstrably does not and waiting will not help.
func Healthy(ctx context.Context, reader client.Reader, target *unstructured.Unstructured, container, image string, since metav1.Time) (healthy, failed bool, err error) {
	switch target.GroupVersionKind().GroupKind() {
	case schema.GroupKind{Group: "apps", Kind: "Deployment"}:
		d := &appsv1.Deployment{}
		if err := convert(target, d); err != nil {
			return false, false, err
		}
		want := int32(1)
		if d.Spec.Replicas != nil {
			want = *d.Spec.Replicas
		}
		s := d.Status
		// Old pods that still serve count as available, so also require that
		// every pod belongs to the new revision.
		return s.ObservedGeneration >= d.Generation && s.UpdatedReplicas == want && s.Replicas == want && s.AvailableReplicas == want, false, nil
	case schema.GroupKind{Group: "apps", Kind: "DaemonSet"}:
		d := &appsv1.DaemonSet{}
		if err := convert(target, d); err != nil {
			return false, false, err
		}
		s := d.Status
		return s.ObservedGeneration >= d.Generation && s.UpdatedNumberScheduled == s.DesiredNumberScheduled && s.NumberAvailable == s.DesiredNumberScheduled, false, nil
	case schema.GroupKind{Kind: "Pod"}:
		p := &corev1.Pod{}
		if err := convert(target, p); err != nil {
			return false, false, err
		}
		return podReady(p), false, nil
	case schema.GroupKind{Group: "batch", Kind: "CronJob"}:
		pods, err := ownedPods(ctx, reader, target)
		if err != nil {
			return false, false, err
		}
		// The change shows only in the next scheduled Job.
		for i := range pods {
			if pods[i].CreationTimestamp.Before(&since) || containerImage(&pods[i].Spec, container) != image {
				continue
			}
			for _, status := range append(append([]corev1.ContainerStatus{}, pods[i].Status.InitContainerStatuses...), pods[i].Status.ContainerStatuses...) {
				if status.Name != container {
					continue
				}
				if status.State.Running != nil || status.State.Terminated != nil {
					return true, false, nil
				}
				if status.State.Waiting != nil && status.State.Waiting.Reason == "ImagePullBackOff" {
					return false, true, nil
				}
			}
		}
		return false, false, nil
	}
	return false, false, fmt.Errorf("health of %s cannot be verified", target.GetKind())
}

func podReady(pod *corev1.Pod) bool {
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady {
			return condition.Status == corev1.ConditionTrue
		}
	}
	return false
}

// ownedPods lists the pods target controls, directly or through its
// ReplicaSets or Jobs. Ownership is checked by UID, not by labels.
func ownedPods(ctx context.Context, reader client.Reader, target *unstructured.Unstructured) ([]corev1.Pod, error) {
	if target.GetKind() == "Pod" {
		pod := corev1.Pod{}
		if err := convert(target, &pod); err != nil {
			return nil, err
		}
		return []corev1.Pod{pod}, nil
	}
	namespace := client.InNamespace(target.GetNamespace())
	owners := map[types.UID]bool{target.GetUID(): true}
	switch target.GetKind() {
	case "Deployment":
		sets, err := ownedReplicaSets(ctx, reader, target)
		if err != nil {
			return nil, err
		}
		for i := range sets {
			owners[sets[i].UID] = true
		}
	case "CronJob":
		jobs := &batchv1.JobList{}
		if err := reader.List(ctx, jobs, namespace); err != nil {
			return nil, err
		}
		for i := range jobs.Items {
			if metav1.IsControlledBy(&jobs.Items[i], target) {
				owners[jobs.Items[i].UID] = true
			}
		}
	}
	list := &corev1.PodList{}
	if err := reader.List(ctx, list, namespace); err != nil {
		return nil, err
	}
	var pods []corev1.Pod
	for i := range list.Items {
		if owner := metav1.GetControllerOf(&list.Items[i]); owner != nil && owners[owner.UID] {
			pods = append(pods, list.Items[i])
		}
	}
	return pods, nil
}

func ownedReplicaSets(ctx context.Context, reader client.Reader, target *unstructured.Unstructured) ([]appsv1.ReplicaSet, error) {
	list := &appsv1.ReplicaSetList{}
	if err := reader.List(ctx, list, client.InNamespace(target.GetNamespace())); err != nil {
		return nil, err
	}
	var owned []appsv1.ReplicaSet
	for i := range list.Items {
		if metav1.IsControlledBy(&list.Items[i], target) {
			owned = append(owned, list.Items[i])
		}
	}
	return owned, nil
}

func podSpecOf(target *unstructured.Unstructured) (*corev1.PodSpec, error) {
	path, ok := policy.PodSpecPath(target.GroupVersionKind())
	if !ok {
		return nil, fmt.Errorf("%s is not supported by auto-remediation", target.GroupVersionKind())
	}
	object, found, err := unstructured.NestedMap(target.Object, path...)
	if err != nil || !found {
		return nil, fmt.Errorf("%s %s has no valid pod spec", target.GetKind(), target.GetName())
	}
	spec := &corev1.PodSpec{}
	return spec, runtime.DefaultUnstructuredConverter.FromUnstructured(object, spec)
}

func containerNames(spec *corev1.PodSpec) []string {
	var names []string
	for _, c := range spec.InitContainers {
		names = append(names, c.Name)
	}
	for _, c := range spec.Containers {
		names = append(names, c.Name)
	}
	return names
}

func containerImage(spec *corev1.PodSpec, name string) string {
	for _, containers := range [][]corev1.Container{spec.InitContainers, spec.Containers} {
		for _, c := range containers {
			if c.Name == name {
				return c.Image
			}
		}
	}
	return ""
}

// CurrentImage returns the image target specifies for container.
func CurrentImage(target *unstructured.Unstructured, container string) (string, error) {
	spec, err := podSpecOf(target)
	if err != nil {
		return "", err
	}
	return containerImage(spec, container), nil
}

// withImage returns a copy of target that uses image in container.
func withImage(target *unstructured.Unstructured, container, image string) (*unstructured.Unstructured, error) {
	path, ok := policy.PodSpecPath(target.GroupVersionKind())
	if !ok {
		return nil, fmt.Errorf("%s is not supported by auto-remediation", target.GroupVersionKind())
	}
	changed := target.DeepCopy()
	for _, field := range []string{"initContainers", "containers"} {
		at := append(append([]string{}, path...), field)
		containers, _, err := unstructured.NestedSlice(changed.Object, at...)
		if err != nil {
			return nil, err
		}
		for _, item := range containers {
			if c, ok := item.(map[string]any); ok && c["name"] == container {
				c["image"] = image
				return changed, unstructured.SetNestedSlice(changed.Object, containers, at...)
			}
		}
	}
	return nil, fmt.Errorf("container %q is not present in the target", container)
}

func convert(from *unstructured.Unstructured, to any) error {
	return runtime.DefaultUnstructuredConverter.FromUnstructured(from.Object, to)
}
