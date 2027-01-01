package conversions

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-logr/logr"
	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/types"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	apitypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/reference"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// AutoRemediationResourceEnabled reports whether selector permits gvk. A bare
// Kind remains supported for backwards compatibility. Qualified selectors are
// exact group/kind matches: "apps/Deployment" or "v1/ConfigMap". The latter
// uses the Kubernetes apiVersion spelling for the core group.
func AutoRemediationResourceEnabled(config *corev1alpha1.K8sGPT, gvk schema.GroupVersionKind) bool {
	if config == nil || config.Spec.AI == nil {
		return false
	}
	for _, selector := range config.Spec.AI.AutoRemediation.Resources {
		selector = strings.TrimSpace(selector)
		if selector == gvk.Kind { // legacy exact Kind selector
			return true
		}
		if selector == gvk.Group+"/"+gvk.Kind || selector == gvk.GroupVersion().String()+"/"+gvk.Kind {
			return true
		}
	}
	return false
}

// resultTarget returns the analyzer-supplied exact target. For legacy Results,
// a fully qualified user selector can safely supply the missing GVK, but only
// when exactly one such selector matches the reported Kind.
func resultTarget(config *corev1alpha1.K8sGPT, item *corev1alpha1.Result) (schema.GroupVersionKind, string, string, error) {
	if target := item.Spec.TargetRef; target != nil {
		if target.APIVersion == "" || target.Kind == "" || target.Name == "" {
			return schema.GroupVersionKind{}, "", "", fmt.Errorf("targetRef must include apiVersion, kind, and name")
		}
		gv, err := schema.ParseGroupVersion(target.APIVersion)
		if err != nil {
			return schema.GroupVersionKind{}, "", "", fmt.Errorf("invalid targetRef apiVersion: %w", err)
		}
		return gv.WithKind(target.Kind), target.Namespace, target.Name, nil
	}

	parts := strings.Split(item.Spec.Name, "/")
	if len(parts) > 2 || len(parts) == 0 || parts[len(parts)-1] == "" {
		return schema.GroupVersionKind{}, "", "", fmt.Errorf("legacy resource name must be namespace/name or a cluster-scoped name")
	}
	namespace, name := "", parts[0]
	if len(parts) == 2 {
		if parts[0] == "" {
			return schema.GroupVersionKind{}, "", "", fmt.Errorf("legacy resource namespace must not be empty")
		}
		namespace, name = parts[0], parts[1]
	}
	if gvk, ok := configuredLegacyGVK(config, item.Spec.Kind); ok {
		return gvk, namespace, name, nil
	}
	switch item.Spec.Kind {
	case "Pod":
		if namespace == "" {
			return schema.GroupVersionKind{}, "", "", fmt.Errorf("legacy Pod result must include namespace/name")
		}
		return corev1.SchemeGroupVersion.WithKind("Pod"), namespace, name, nil
	case "Deployment":
		if namespace == "" {
			return schema.GroupVersionKind{}, "", "", fmt.Errorf("legacy Deployment result must include namespace/name")
		}
		return schema.GroupVersion{Group: "apps", Version: "v1"}.WithKind("Deployment"), namespace, name, nil
	default:
		return schema.GroupVersionKind{}, "", "", fmt.Errorf("legacy Result lacks targetRef or a unique fully qualified resource selector for kind %q", item.Spec.Kind)
	}
}

func configuredLegacyGVK(config *corev1alpha1.K8sGPT, kind string) (schema.GroupVersionKind, bool) {
	if config == nil || config.Spec.AI == nil {
		return schema.GroupVersionKind{}, false
	}
	var matches []schema.GroupVersionKind
	for _, selector := range config.Spec.AI.AutoRemediation.Resources {
		gvk, ok := fullyQualifiedSelector(strings.TrimSpace(selector))
		if ok && gvk.Kind == kind {
			matches = append(matches, gvk)
		}
	}
	if len(matches) != 1 {
		return schema.GroupVersionKind{}, false
	}
	return matches[0], true
}

func fullyQualifiedSelector(selector string) (schema.GroupVersionKind, bool) {
	parts := strings.Split(selector, "/")
	var groupVersion, kind string
	switch len(parts) {
	case 3:
		groupVersion, kind = parts[0]+"/"+parts[1], parts[2]
	case 2:
		// v1/ConfigMap is the fully-qualified spelling for the core group.
		if !strings.HasPrefix(parts[0], "v") || parts[0] == "v" {
			return schema.GroupVersionKind{}, false
		}
		groupVersion, kind = parts[0], parts[1]
	default:
		return schema.GroupVersionKind{}, false
	}
	if kind == "" {
		return schema.GroupVersionKind{}, false
	}
	gv, err := schema.ParseGroupVersion(groupVersion)
	if err != nil {
		return schema.GroupVersionKind{}, false
	}
	return gv.WithKind(kind), true
}

// resolveRootController follows controller ownership from a finding to the
// object that defines the desired state. Changing anything below it would be
// reverted, so an intermediate ReplicaSet or Job is never a target.
func resolveRootController(ctx context.Context, rc client.Reader, gvk schema.GroupVersionKind, namespace, name string) (*unstructured.Unstructured, error) {
	for range 8 { // protects against malformed ownership cycles
		current := &unstructured.Unstructured{}
		current.SetGroupVersionKind(gvk)
		if err := rc.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, current); err != nil {
			return nil, err
		}
		owner := metav1.GetControllerOf(current)
		if owner == nil {
			return current, nil
		}
		ownerGV, err := schema.ParseGroupVersion(owner.APIVersion)
		if err != nil {
			return nil, fmt.Errorf("invalid controller owner apiVersion %q: %w", owner.APIVersion, err)
		}
		gvk, name = ownerGV.WithKind(owner.Kind), owner.Name
	}
	return nil, fmt.Errorf("controller ownership depth exceeded")
}

// ResultsToEligibleResources maps findings to the enabled objects that define
// their desired state. Each object is returned once, however many of its pods
// have findings.
func ResultsToEligibleResources(ctx context.Context, config *corev1alpha1.K8sGPT, rc client.Reader, scheme *runtime.Scheme, logger logr.Logger, items *corev1alpha1.ResultList) []types.EligibleResource {
	eligible := []types.EligibleResource{}
	seen := map[apitypes.UID]bool{}
	for i := range items.Items {
		item := &items.Items[i]
		gvk, namespace, name, err := resultTarget(config, item)
		if err != nil {
			logger.V(1).Info("Finding has no exact remediation target", "ResultRef", item.Name, "reason", err.Error())
			continue
		}
		target, err := resolveRootController(ctx, rc, gvk, namespace, name)
		if err != nil {
			logger.Error(err, "unable to load remediation target", "ResultRef", item.Name, "GVK", gvk.String())
			continue
		}
		if !AutoRemediationResourceEnabled(config, target.GroupVersionKind()) {
			logger.V(1).Info("Resource not enabled for auto-remediation", "ResultRef", item.Name, "GVK", target.GroupVersionKind().String())
			continue
		}
		// The analyzer may have seen an object that was recreated since.
		if ref := item.Spec.TargetRef; ref != nil && ref.UID != "" && target.GetName() == ref.Name && target.GetKind() == ref.Kind && ref.UID != target.GetUID() {
			logger.Info("targetRef does not match live object", "ResultRef", item.Name)
			continue
		}
		if uid := target.GetUID(); uid != "" {
			if seen[uid] {
				continue
			}
			seen[uid] = true
		}
		resultRef, err := reference.GetReference(scheme, item)
		if err != nil {
			logger.Error(err, "unable to create Result reference", "Name", item.Name)
			continue
		}
		groupVersion := target.GetAPIVersion()
		eligible = append(eligible, types.EligibleResource{
			ResultRef: *resultRef,
			ObjectRef: corev1.ObjectReference{
				APIVersion: groupVersion,
				Kind:       target.GetKind(),
				Namespace:  target.GetNamespace(),
				Name:       target.GetName(),
				UID:        target.GetUID(),
			},
			GVK:    groupVersion,
			Object: target,
		})
	}
	return eligible
}
