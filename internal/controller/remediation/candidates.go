package remediation

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/agnivade/levenshtein"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/remediation/policy"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const maxTagCandidates = 8

// Sources of a candidate image, from most to least trusted.
const (
	SourceHealthyRevision  = "healthy-revision"
	SourcePreviousRevision = "previous-revision"
	SourceRegistryTag      = "registry-tag"
)

// Candidate is an image that is known to exist.
type Candidate struct {
	Image  string
	Source string
}

type revision struct {
	number  int64
	image   string
	healthy bool
}

// candidates returns the allowed images for finding, most trusted first. A
// decline reason is returned when another image would not fix the finding.
func candidates(ctx context.Context, reader client.Reader, registry Registry, target *unstructured.Unstructured, finding Finding, allowed, exclude []string) (result []Candidate, decline string, err error) {
	reachable := false
	if registry != nil {
		exists, err := registry.Exists(ctx, finding.Image)
		if err == nil && exists {
			return nil, "the image exists in its registry, so the pull fails for another reason", nil
		}
		reachable = err == nil
	}

	seen := map[string]bool{finding.Image: true}
	for _, image := range exclude {
		seen[image] = true
	}
	add := func(image, source string) {
		if image != "" && !seen[image] && policy.ImageAllowed(finding.Image, image, allowed) == nil {
			seen[image] = true
			result = append(result, Candidate{Image: image, Source: source})
		}
	}

	revisions, err := revisionsOf(ctx, reader, target, finding.Container)
	if err != nil {
		return nil, "", err
	}
	for _, r := range revisions {
		if r.healthy {
			add(r.image, SourceHealthyRevision)
		}
	}
	if registry == nil {
		return result, "", nil
	}
	// An old revision that no longer runs proves nothing by itself.
	for _, r := range revisions {
		if r.healthy || seen[r.image] {
			continue
		}
		if exists, err := registry.Exists(ctx, r.image); err == nil && exists {
			add(r.image, SourcePreviousRevision)
		}
	}
	if !reachable {
		return result, "", nil
	}
	ref, err := name.NewTag(finding.Image)
	if err != nil || strings.Contains(finding.Image, "@") {
		return result, "", nil // digests and invalid references have no similar tag
	}
	tags, err := registry.Tags(ctx, ref.Context().Name())
	if err != nil {
		return result, "", nil // listing is optional; many registries forbid it
	}
	repository := strings.TrimSuffix(finding.Image, ":"+ref.TagStr())
	for _, tag := range similarTags(ref.TagStr(), tags) {
		add(repository+":"+tag, SourceRegistryTag)
	}
	return result, "", nil
}

// similarTags returns the tags closest to wanted, dropping unrelated ones.
func similarTags(wanted string, tags []string) []string {
	type scored struct {
		tag      string
		distance int
	}
	limit := max(2, len(wanted)/2)
	var close []scored
	for _, tag := range tags {
		// Signatures and attestations are stored as tags, but are not images.
		if tag == wanted || strings.HasPrefix(tag, "sha256-") {
			continue
		}
		if distance := levenshtein.ComputeDistance(wanted, tag); distance <= limit {
			close = append(close, scored{tag, distance})
		}
	}
	sort.Slice(close, func(i, j int) bool {
		if close[i].distance != close[j].distance {
			return close[i].distance < close[j].distance
		}
		return close[i].tag > close[j].tag
	})
	var result []string
	for i := 0; i < len(close) && i < maxTagCandidates; i++ {
		result = append(result, close[i].tag)
	}
	return result
}

// revisionsOf returns the images container used in other revisions of target,
// newest first. A revision is healthy when one of its pods is ready now.
func revisionsOf(ctx context.Context, reader client.Reader, target *unstructured.Unstructured, container string) ([]revision, error) {
	var revisions []revision
	switch target.GetKind() {
	case "Deployment":
		sets, err := ownedReplicaSets(ctx, reader, target)
		if err != nil {
			return nil, err
		}
		for i := range sets {
			number, _ := strconv.ParseInt(sets[i].Annotations["deployment.kubernetes.io/revision"], 10, 64)
			revisions = append(revisions, revision{number, containerImage(&sets[i].Spec.Template.Spec, container), sets[i].Status.AvailableReplicas > 0})
		}
	case "DaemonSet", "StatefulSet":
		pods, err := ownedPods(ctx, reader, target)
		if err != nil {
			return nil, err
		}
		list := &appsv1.ControllerRevisionList{}
		if err := reader.List(ctx, list, client.InNamespace(target.GetNamespace())); err != nil {
			return nil, err
		}
		for i := range list.Items {
			item := &list.Items[i]
			if !metav1.IsControlledBy(item, target) {
				continue
			}
			data := struct {
				Spec struct {
					Template corev1.PodTemplateSpec `json:"template"`
				} `json:"spec"`
			}{}
			if err := json.Unmarshal(item.Data.Raw, &data); err != nil {
				return nil, fmt.Errorf("decode ControllerRevision %s: %w", item.Name, err)
			}
			healthy := false
			for j := range pods {
				// StatefulSet pods carry the revision name, DaemonSet pods its hash.
				hash := pods[j].Labels[appsv1.ControllerRevisionHashLabelKey]
				if hash != "" && (hash == item.Name || hash == item.Labels[appsv1.ControllerRevisionHashLabelKey]) && podReady(&pods[j]) {
					healthy = true
				}
			}
			revisions = append(revisions, revision{item.Revision, containerImage(&data.Spec.Template.Spec, container), healthy})
		}
	}
	sort.SliceStable(revisions, func(i, j int) bool { return revisions[i].number > revisions[j].number })
	return revisions, nil
}
