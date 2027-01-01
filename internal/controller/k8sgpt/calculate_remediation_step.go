package k8sgpt

import (
	"context"
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/go-logr/logr"
	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/conversions"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/remediation"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/types"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type calculateRemediationStep struct {
	logger logr.Logger
	next   K8sGPT
}

func (step *calculateRemediationStep) execute(instance *K8sGPTInstance) (ctrl.Result, error) {
	config := instance.K8sgptConfig
	if !config.Spec.AI.AutoRemediation.Enabled {
		return instance.R.FinishReconcile(nil, false, config.Name, config)
	}
	results, err := EmitIfNotHistorical(instance)
	if err != nil {
		return instance.R.FinishReconcile(err, false, config.Name, config)
	}
	reader := instance.R.remediationReader()
	eligible := conversions.ResultsToEligibleResources(instance.Ctx, config, reader, instance.R.Scheme, step.logger, results)
	for _, resource := range eligible {
		if err := ensureMutation(instance.Ctx, instance.R.Client, reader, config, resource, step.logger); err != nil {
			return instance.R.FinishReconcile(err, false, config.Name, config)
		}
	}

	if gauge := instance.R.MetricsBuilder.GetGaugeVec("k8sgpt_mutations_count"); gauge != nil {
		mutations := &corev1alpha1.MutationList{}
		if err := instance.R.List(instance.Ctx, mutations, client.InNamespace(config.Namespace), client.MatchingLabels(ownerLabels(config))); err != nil {
			return instance.R.FinishReconcile(err, false, config.Name, config)
		}
		gauge.WithLabelValues("mutations", config.Name).Set(float64(len(mutations.Items)))
	}
	return instance.R.FinishReconcile(nil, false, config.Name, config)
}

// remediationReader reads targets uncached: the operator must not start an
// informer for every pod in the cluster to look at a few failing workloads.
func (r *K8sGPTReconciler) remediationReader() client.Reader {
	if r.APIReader != nil {
		return r.APIReader
	}
	return r.Client
}

// ensureMutation keeps one Mutation per target. It creates none unless a pod
// of the target fails to pull its image, and restarts a finished one only for
// a new failure.
func ensureMutation(ctx context.Context, c client.Client, reader client.Reader, config *corev1alpha1.K8sGPT, resource types.EligibleResource, logger logr.Logger) error {
	findings, err := remediation.Diagnose(ctx, reader, resource.Object)
	if err != nil {
		logger.V(1).Info("Target cannot be remediated", "target", resource.ObjectRef.Name, "reason", err.Error())
		return nil
	}
	if len(findings) == 0 {
		return nil
	}

	mutation := &corev1alpha1.Mutation{}
	key := client.ObjectKey{Namespace: config.Namespace, Name: mutationName(config.Name, resource.ObjectRef)}
	err = reader.Get(ctx, key, mutation)
	if apierrors.IsNotFound(err) {
		mutation = &corev1alpha1.Mutation{
			ObjectMeta: metav1.ObjectMeta{
				Name:            key.Name,
				Namespace:       key.Namespace,
				Labels:          ownerLabels(config),
				OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(config, corev1alpha1.GroupVersion.WithKind("K8sGPT"))},
			},
			Spec: corev1alpha1.MutationSpec{
				ResourceRef: resource.ObjectRef,
				ResourceGVK: resource.GVK,
				ResultRef:   resource.ResultRef,
			},
		}
		return client.IgnoreAlreadyExists(c.Create(ctx, mutation))
	}
	if err != nil {
		return err
	}
	if !metav1.IsControlledBy(mutation, config) || !mutation.DeletionTimestamp.IsZero() {
		return nil
	}

	restart := needsRestart(mutation, findings, config.Spec.AI.AutoRemediation.EffectiveCooldown())
	if !restart && mutation.Status.Phase != corev1alpha1.AutoRemediationPhaseNotStarted {
		return nil
	}
	// Findings are named after pods, which come and go.
	if restart || mutation.Spec.ResultRef.UID != resource.ResultRef.UID {
		mutation.Spec.ResultRef = resource.ResultRef
		if restart {
			mutation.Spec.ApprovedPatchHash = "" // approvals are for one failure
		}
		if err := c.Update(ctx, mutation); err != nil {
			return ignoreConflict(err)
		}
	}
	if !restart {
		return nil
	}
	mutation.Status = corev1alpha1.MutationStatus{Message: "New failure found"}
	return ignoreConflict(c.Status().Update(ctx, mutation))
}

// needsRestart reports whether a finished mutation should handle findings. An
// image the operator gave up on is not retried until someone changes it.
func needsRestart(mutation *corev1alpha1.Mutation, findings []remediation.Finding, cooldown time.Duration) bool {
	status := mutation.Status
	switch status.Phase {
	case corev1alpha1.AutoRemediationPhaseSuccessful:
		return status.AppliedAt == nil || time.Since(status.AppliedAt.Time) >= cooldown
	case corev1alpha1.AutoRemediationAborted, corev1alpha1.AutoRemediationPhaseFailed:
		return !slices.ContainsFunc(findings, func(f remediation.Finding) bool {
			return f.Container == status.Container && f.Image == status.CurrentImage
		})
	}
	return false
}

func ignoreConflict(err error) error {
	if apierrors.IsConflict(err) {
		return nil // the next analysis tries again
	}
	return err
}

func ownerLabels(config *corev1alpha1.K8sGPT) map[string]string {
	return map[string]string{
		"k8sgpts.k8sgpt.ai/name":      config.Name,
		"k8sgpts.k8sgpt.ai/namespace": config.Namespace,
	}
}

// mutationName is stable per target. The UID in the digest keeps a recreated
// object apart from its predecessor.
func mutationName(owner string, ref corev1.ObjectReference) string {
	digest := sha256.Sum256([]byte(strings.Join([]string{owner, ref.APIVersion, ref.Kind, ref.Namespace, ref.Name, string(ref.UID)}, "/")))
	prefix := strings.ToLower(ref.Kind) + "-" + ref.Name
	if len(prefix) > 50 {
		prefix = strings.TrimRight(prefix[:50], "-.")
	}
	return fmt.Sprintf("%s-%x", prefix, digest[:6])
}

func (step *calculateRemediationStep) setNext(next K8sGPT) {
	step.next = next
}
