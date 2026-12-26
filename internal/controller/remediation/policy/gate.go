// Package policy provides deterministic, local safety checks for automatic
// remediation proposals. It does not decide whether a diagnosis is correct: it
// constrains which object, which field and which value a proposal can change.
package policy

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/google/go-containerregistry/pkg/name"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
)

// Input contains the object fetched immediately before the decision and the
// proposed replacement. Live must come from the API server, not a cache.
type Input struct {
	Live     *unstructured.Unstructured
	Proposed *unstructured.Unstructured

	// UID and CurrentImage are what the proposal was made for. A recreated
	// object, or one whose image changed since, makes the proposal stale.
	// Unrelated updates, such as status or scaling, do not.
	UID          types.UID
	CurrentImage string

	// AllowedRepositories extends the repository already used by the container.
	AllowedRepositories []string
	// Restore marks a rollback. The image was on the object before, so its
	// repository is not checked. It may not even be a valid reference.
	Restore bool
}

// Change is one semantic JSON-pointer change calculated by the operator.
type Change struct {
	Path string
	Old  any
	New  any
}

// PatchOperation is an RFC 6902 operation.
type PatchOperation struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value,omitempty"`
}

// Decision is the outcome of Evaluate, with an auditable reason.
type Decision struct {
	Allowed bool
	Reason  string
	Changes []Change
	Patch   []PatchOperation
}

// podSpecPaths is a closed registry of the kinds that can be remediated and
// the location of their pod spec. Adding a kind is a code review decision.
//
// Job is absent because its pod template is immutable, and ReplicaSet because
// changing its template does not replace existing pods.
var podSpecPaths = map[schema.GroupVersionKind][]string{
	{Version: "v1", Kind: "Pod"}:                        {"spec"},
	{Group: "apps", Version: "v1", Kind: "Deployment"}:  {"spec", "template", "spec"},
	{Group: "apps", Version: "v1", Kind: "DaemonSet"}:   {"spec", "template", "spec"},
	{Group: "apps", Version: "v1", Kind: "StatefulSet"}: {"spec", "template", "spec"},
	{Group: "batch", Version: "v1", Kind: "CronJob"}:    {"spec", "jobTemplate", "spec", "template", "spec"},
}

// PodSpecPath returns where gvk keeps its pod spec, or false when the kind
// cannot be remediated.
func PodSpecPath(gvk schema.GroupVersionKind) ([]string, bool) {
	path, ok := podSpecPaths[gvk]
	return append([]string(nil), path...), ok
}

// Evaluate allows exactly one container image replacement, to an allowed
// repository, on a supported object that no controller owns.
func Evaluate(in Input) Decision {
	if in.Live == nil || in.Proposed == nil {
		return rejected(nil, "live and proposed objects are required")
	}
	if in.UID == "" || in.Live.GetUID() != in.UID {
		return rejected(nil, "live object UID does not match the proposal")
	}
	if !sameIdentity(in.Proposed, in.Live) {
		return rejected(nil, "proposed object must exactly match target apiVersion, kind, namespace, name, and UID")
	}
	gvk := in.Live.GroupVersionKind()
	podSpec, ok := podSpecPaths[gvk]
	if !ok {
		return rejected(nil, fmt.Sprintf("no remediation policy registered for %s", gvk.String()))
	}
	if owner := metav1.GetControllerOf(in.Live); owner != nil {
		return rejected(nil, fmt.Sprintf("target is controlled by %s %s, which would revert the change", owner.Kind, owner.Name))
	}

	changes := diff("", normalized(in.Live.Object), normalized(in.Proposed.Object))
	if len(changes) != 1 {
		return rejected(changes, fmt.Sprintf("proposal changes %d paths; exactly one is required", len(changes)))
	}
	change := changes[0]
	if !imagePath("/"+strings.Join(podSpec, "/"), change.Path) {
		return rejected(changes, fmt.Sprintf("path is not allowlisted: %s", change.Path))
	}
	oldImage, oldOK := change.Old.(string)
	newImage, newOK := change.New.(string)
	if !oldOK || !newOK {
		return rejected(changes, fmt.Sprintf("only image replacement is allowed: %s", change.Path))
	}
	if oldImage != in.CurrentImage {
		return rejected(changes, "the image of the target changed since the proposal")
	}
	if !in.Restore {
		if err := ImageAllowed(oldImage, newImage, in.AllowedRepositories); err != nil {
			return rejected(changes, err.Error())
		}
	}
	return Decision{
		Allowed: true,
		Changes: changes,
		Patch:   []PatchOperation{{Op: "replace", Path: change.Path, Value: newImage}},
	}
}

// ImageAllowed reports whether proposed may replace current. The repository
// must stay the same unless allowed lists the new one.
func ImageAllowed(current, proposed string, allowed []string) error {
	next, err := name.ParseReference(proposed)
	if err != nil {
		return fmt.Errorf("proposed image is not a valid reference: %w", err)
	}
	repository := next.Context().Name()
	if ref, err := name.ParseReference(current); err == nil && ref.Context().Name() == repository {
		return nil
	}
	for _, entry := range allowed {
		if repositoryMatches(strings.TrimSpace(entry), repository) {
			return nil
		}
	}
	return fmt.Errorf("repository %s is neither the current one nor in allowedRepositories", repository)
}

func repositoryMatches(entry, repository string) bool {
	if prefix, ok := strings.CutSuffix(entry, "/*"); ok {
		// Normalize docker.io the same way parsed references are.
		if prefix == "docker.io" || strings.HasPrefix(prefix, "docker.io/") {
			prefix = "index." + prefix
		}
		return prefix != "" && strings.HasPrefix(repository, prefix+"/")
	}
	parsed, err := name.NewRepository(entry)
	return err == nil && parsed.Name() == repository
}

// ManualOnly returns why the operator must not apply a change to live itself,
// or an empty string. The proposal is still useful to a human.
func ManualOnly(live *unstructured.Unstructured) string {
	labels, annotations := live.GetLabels(), live.GetAnnotations()
	switch {
	case annotations["argocd.argoproj.io/tracking-id"] != "" || labels["argocd.argoproj.io/instance"] != "":
		return "managed by Argo CD; change the source instead"
	case labels["kustomize.toolkit.fluxcd.io/name"] != "" || labels["helm.toolkit.fluxcd.io/name"] != "":
		return "managed by Flux; change the source instead"
	case annotations["meta.helm.sh/release-name"] != "" || labels["app.kubernetes.io/managed-by"] == "Helm":
		return "managed by Helm; change the release values instead"
	}
	strategy, _, _ := unstructured.NestedString(live.Object, "spec", "updateStrategy", "type")
	switch live.GetKind() {
	case "StatefulSet":
		return "a StatefulSet does not replace a pod that never became ready; change the image and delete the pod"
	case "DaemonSet":
		if strategy == "OnDelete" {
			return "the DaemonSet uses the OnDelete strategy; change the image and delete the pods"
		}
	}
	return ""
}

func rejected(changes []Change, reason string) Decision {
	return Decision{Reason: reason, Changes: changes}
}

func sameIdentity(a, b *unstructured.Unstructured) bool {
	return a.GetAPIVersion() == b.GetAPIVersion() && a.GetKind() == b.GetKind() &&
		a.GetNamespace() == b.GetNamespace() && a.GetName() == b.GetName() && a.GetUID() == b.GetUID()
}

func imagePath(podSpec, path string) bool {
	rest, ok := strings.CutPrefix(path, podSpec+"/")
	if !ok {
		return false
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 3 || (parts[0] != "containers" && parts[0] != "initContainers") || parts[2] != "image" || parts[1] == "" {
		return false
	}
	return strings.Trim(parts[1], "0123456789") == ""
}

func normalized(object map[string]any) any {
	copy := deepCopy(object).(map[string]any)
	delete(copy, "status")
	if metadata, ok := copy["metadata"].(map[string]any); ok {
		for _, key := range []string{"uid", "resourceVersion", "generation", "creationTimestamp", "deletionTimestamp", "managedFields", "selfLink"} {
			delete(metadata, key)
		}
	}
	return copy
}

func deepCopy(value any) any {
	data, _ := json.Marshal(value)
	var copied any
	_ = json.Unmarshal(data, &copied)
	return copied
}

func diff(path string, old, new any) []Change {
	if oldMap, ok := old.(map[string]any); ok {
		if newMap, same := new.(map[string]any); same {
			keys := make(map[string]struct{}, len(oldMap)+len(newMap))
			for key := range oldMap {
				keys[key] = struct{}{}
			}
			for key := range newMap {
				keys[key] = struct{}{}
			}
			ordered := make([]string, 0, len(keys))
			for key := range keys {
				ordered = append(ordered, key)
			}
			sort.Strings(ordered)
			var result []Change
			for _, key := range ordered {
				result = append(result, diff(path+"/"+escape(key), oldMap[key], newMap[key])...)
			}
			return result
		}
	}
	if oldList, ok := old.([]any); ok {
		if newList, same := new.([]any); same {
			max := len(oldList)
			if len(newList) > max {
				max = len(newList)
			}
			var result []Change
			for i := 0; i < max; i++ {
				var before, after any
				if i < len(oldList) {
					before = oldList[i]
				}
				if i < len(newList) {
					after = newList[i]
				}
				result = append(result, diff(fmt.Sprintf("%s/%d", path, i), before, after)...)
			}
			return result
		}
	}
	if equal(old, new) {
		return nil
	}
	return []Change{{Path: path, Old: old, New: new}}
}

func equal(a, b any) bool {
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	return string(left) == string(right)
}

func escape(segment string) string {
	return strings.ReplaceAll(strings.ReplaceAll(segment, "~", "~0"), "/", "~1")
}
