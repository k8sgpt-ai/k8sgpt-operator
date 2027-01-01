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

package mutation

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	corev1alpha1 "github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/conversions"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/remediation"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/remediation/policy"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/shared"
	metricspkg "github.com/k8sgpt-ai/k8sgpt-operator/pkg/metrics"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
)

const (
	legacyFinalizer = "mutation.finalizer.k8sgpt.ai"

	nextPhaseDelay = time.Second      // continue with the next phase
	verifyInterval = 10 * time.Second // while waiting for a rollout
	waitInterval   = 30 * time.Second // while waiting for a person or a slot
)

var mutationControllerLog = ctrl.Log.WithName("mutation-controller")

// MutationReconciler moves a Mutation through its phases:
//
//	NotStarted -> Proposed -> InProgress -> Completed -> Pending -> Successful
//	                                                        |
//	              NotStarted or Failed  <-  RollingBack  <--+
//
// A Mutation only names a target. Every decision is made from live cluster
// state, and each write is preceded by a status update that records the intent,
// so an interrupted reconcile continues instead of losing track of a change.
type MutationReconciler struct {
	client.Client
	Scheme         *runtime.Scheme
	MetricsBuilder *metricspkg.MetricBuilder

	// APIReader bypasses the cache. Decisions must not use stale objects.
	APIReader client.Reader
	// Executor writes to remediation targets. It should use an identity that is
	// allowed to do nothing else. Defaults to Client.
	Executor client.Writer
	// NewRegistry overrides the registry client, for tests.
	NewRegistry func(authn.Keychain) remediation.Registry
}

// +kubebuilder:rbac:groups=core.k8sgpt.ai,resources=mutations,verbs=create;update;patch;delete
// +kubebuilder:rbac:groups=core.k8sgpt.ai,resources=mutations/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.k8sgpt.ai,resources=mutations/finalizers,verbs=update

// Reconcile advances one Mutation by at most one phase.
func (r *MutationReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	m := &corev1alpha1.Mutation{}
	if err := r.reader().Get(ctx, req.NamespacedName, m); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if !m.DeletionTimestamp.IsZero() {
		// Deleting a Mutation cancels it. Never act on the target here.
		if controllerutil.RemoveFinalizer(m, legacyFinalizer) {
			return ctrl.Result{}, client.IgnoreNotFound(r.Update(ctx, m))
		}
		return ctrl.Result{}, nil
	}
	if finished(m) {
		return ctrl.Result{}, nil
	}

	config, problem, err := r.owner(ctx, m)
	if err != nil {
		return ctrl.Result{}, err
	}
	if problem != "" {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, problem)
	}
	settings := config.Spec.AI.AutoRemediation
	if !settings.Enabled {
		return r.wait(ctx, m, "Paused: auto-remediation is disabled", waitInterval)
	}

	target, problem, err := r.target(ctx, m, config)
	if err != nil {
		return ctrl.Result{}, err
	}
	if problem != "" {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, problem)
	}

	switch m.Status.Phase {
	case corev1alpha1.AutoRemediationPhaseNotStarted:
		return r.propose(ctx, m, config, target)
	case corev1alpha1.AutoRemediationPhaseProposed:
		return r.authorize(ctx, m, settings, target)
	case corev1alpha1.AutoRemediationPhaseInProgress:
		return r.apply(ctx, m, settings, target)
	case corev1alpha1.AutoRemediationPhaseCompleted, corev1alpha1.AutoRemediationPending:
		return r.verify(ctx, m, settings, target)
	case corev1alpha1.AutoRemediationPhaseRollingBack:
		return r.rollBack(ctx, m, settings, target)
	}
	return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, fmt.Sprintf("Unknown phase %d", m.Status.Phase))
}

func finished(m *corev1alpha1.Mutation) bool {
	switch m.Status.Phase {
	case corev1alpha1.AutoRemediationPhaseSuccessful, corev1alpha1.AutoRemediationAborted, corev1alpha1.AutoRemediationPhaseFailed:
		return true
	}
	return false
}

// owner returns the K8sGPT resource that created m, or why m is not valid.
func (r *MutationReconciler) owner(ctx context.Context, m *corev1alpha1.Mutation) (*corev1alpha1.K8sGPT, string, error) {
	ref := metav1.GetControllerOf(m)
	if ref == nil || ref.Kind != "K8sGPT" || !strings.HasPrefix(ref.APIVersion, corev1alpha1.GroupVersion.Group+"/") {
		return nil, "Not created by a K8sGPT resource", nil
	}
	config := &corev1alpha1.K8sGPT{}
	err := r.reader().Get(ctx, client.ObjectKey{Namespace: m.Namespace, Name: ref.Name}, config)
	if apierrors.IsNotFound(err) || (err == nil && config.UID != ref.UID) {
		return nil, "The K8sGPT resource that created this Mutation no longer exists", nil
	}
	if err != nil {
		return nil, "", err
	}
	if config.Spec.AI == nil {
		return nil, "The K8sGPT resource has no AI configuration", nil
	}
	return config, "", nil
}

// target returns the live target of m, or why it may not be remediated.
func (r *MutationReconciler) target(ctx context.Context, m *corev1alpha1.Mutation, config *corev1alpha1.K8sGPT) (*unstructured.Unstructured, string, error) {
	gv, err := schema.ParseGroupVersion(m.Spec.ResourceGVK)
	if err != nil {
		return nil, "Invalid target group and version", nil
	}
	ref := m.Spec.ResourceRef
	gvk := gv.WithKind(ref.Kind)
	if _, ok := policy.PodSpecPath(gvk); !ok {
		return nil, fmt.Sprintf("%s is not supported by auto-remediation", gvk.Kind), nil
	}
	if !conversions.AutoRemediationResourceEnabled(config, gvk) {
		return nil, fmt.Sprintf("%s is not enabled in autoRemediation.resources", gvk.Kind), nil
	}
	if scope := config.Spec.TargetNamespace; scope != "" && ref.Namespace != scope {
		return nil, "The target is outside of targetNamespace", nil
	}
	target := &unstructured.Unstructured{}
	target.SetGroupVersionKind(gvk)
	err = r.reader().Get(ctx, client.ObjectKey{Namespace: ref.Namespace, Name: ref.Name}, target)
	if apierrors.IsNotFound(err) || (err == nil && (ref.UID == "" || target.GetUID() != ref.UID)) {
		return nil, "The target no longer exists", nil
	}
	return target, "", err
}

func (r *MutationReconciler) propose(ctx context.Context, m *corev1alpha1.Mutation, config *corev1alpha1.K8sGPT, target *unstructured.Unstructured) (ctrl.Result, error) {
	if next := m.Status.NextAttemptAt; next != nil && time.Until(next.Time) > 0 {
		return ctrl.Result{RequeueAfter: time.Until(next.Time)}, nil
	}
	result := &corev1alpha1.Result{}
	err := r.reader().Get(ctx, client.ObjectKey{Namespace: m.Spec.ResultRef.Namespace, Name: m.Spec.ResultRef.Name}, result)
	if err != nil && !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}
	if err != nil || m.Spec.ResultRef.Namespace != config.Namespace || !metav1.IsControlledBy(result, config) {
		// The next analysis refreshes the reference if the failure persists.
		findings, err := remediation.Diagnose(ctx, r.reader(), target)
		if err != nil {
			return ctrl.Result{}, err
		}
		if len(findings) == 0 {
			return r.finish(ctx, m, corev1alpha1.AutoRemediationPhaseSuccessful, "Resolved without a change")
		}
		return r.wait(ctx, m, "Waiting for a current finding", waitInterval)
	}

	settings := config.Spec.AI.AutoRemediation
	planner := remediation.Planner{Reader: r.reader()}
	if lookup := settings.EffectiveRegistryLookup(); lookup != corev1alpha1.RegistryLookupDisabled {
		var keychain authn.Keychain = authn.NewMultiKeychain()
		if lookup == corev1alpha1.RegistryLookupPullSecrets {
			if keychain, err = remediation.PullSecretKeychain(ctx, r.reader(), target); err != nil {
				return r.retry(ctx, m, err)
			}
		}
		if r.NewRegistry != nil {
			planner.Registry = r.NewRegistry(keychain)
		} else {
			planner.Registry = remediation.NewRegistry(keychain)
		}
	}
	if config.Spec.AI.Enabled {
		server, _ := shared.GetQueryServer(client.ObjectKeyFromObject(config))
		planner.Model = remediation.ServerModel{Client: server.Client, Backend: server.Backend}
	}
	plan, err := planner.Plan(ctx, remediation.Request{
		Target:              target,
		FindingText:         findingText(result, config.Spec.AI.Anonymize == nil || *config.Spec.AI.Anonymize),
		AllowedRepositories: settings.AllowedRepositories,
		ExcludedImages:      m.Status.FailedImages,
	})
	if err != nil {
		return r.retry(ctx, m, err)
	}

	if plan.Outcome == remediation.OutcomeHealthy {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationPhaseSuccessful, "Resolved without a change")
	}
	s := &m.Status
	if s.CurrentImage != plan.Finding.Image || s.Container != plan.Finding.Container {
		// A different failure. Earlier attempts say nothing about it.
		s.Attempts, s.FailedImages = 0, nil
	}
	s.Container, s.CurrentImage, s.FindingReason = plan.Finding.Container, plan.Finding.Image, plan.Finding.Reason
	s.ProposedImage, s.ProposalSource = plan.Candidate.Image, plan.Candidate.Source
	s.ChangedPaths, s.PatchHash, s.ManualOnly = plan.ChangedPaths, plan.Hash, plan.ManualOnly
	s.NextAttemptAt, s.AppliedAt = nil, nil
	if plan.Outcome == remediation.OutcomeDecline {
		s.PolicyDecision = "rejected"
		return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, "No change proposed: "+plan.Reason)
	}
	s.PolicyDecision = "approved"
	return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseProposed, "Proposed", nextPhaseDelay)
}

// authorize decides whether the proposal in m may be applied now.
func (r *MutationReconciler) authorize(ctx context.Context, m *corev1alpha1.Mutation, settings corev1alpha1.AutoRemediation, target *unstructured.Unstructured) (ctrl.Result, error) {
	// A proposal may wait for days. Check that it still matches the cluster.
	findings, err := remediation.Diagnose(ctx, r.reader(), target)
	if err != nil {
		return ctrl.Result{}, err
	}
	if len(findings) == 0 {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationPhaseSuccessful, "Resolved without a change")
	}
	if len(findings) != 1 || findings[0].Container != m.Status.Container || findings[0].Image != m.Status.CurrentImage {
		return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseNotStarted, "The target changed; proposing again", nextPhaseDelay)
	}
	if reason := unauthorized(m, settings, target); reason != "" {
		return r.wait(ctx, m, reason, waitInterval)
	}
	inFlight, err := r.inFlight(ctx, m)
	if err != nil {
		return ctrl.Result{}, err
	}
	if inFlight >= settings.EffectiveMaxInFlight() {
		return r.wait(ctx, m, "Waiting for other remediations to finish", waitInterval)
	}
	m.Status.Attempts++
	return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseInProgress, "Applying", nextPhaseDelay)
}

// unauthorized returns why the proposal in m must not be applied, if at all.
func unauthorized(m *corev1alpha1.Mutation, settings corev1alpha1.AutoRemediation, target *unstructured.Unstructured) string {
	if reason := policy.ManualOnly(target); reason != "" {
		return "Proposed for manual change: " + reason
	}
	hash := remediation.PatchHash(target, m.Status.Container, m.Status.CurrentImage, m.Status.ProposedImage)
	switch settings.EffectiveMode() {
	case corev1alpha1.AutoRemediationModeAuto:
		return ""
	case corev1alpha1.AutoRemediationModeApprove:
		if m.Spec.ApprovedPatchHash == hash {
			return ""
		}
		return "Waiting for approval of patch " + hash
	}
	return "Proposed; mode is Propose, so nothing is applied"
}

func (r *MutationReconciler) inFlight(ctx context.Context, self *corev1alpha1.Mutation) (int, error) {
	list := &corev1alpha1.MutationList{}
	if err := r.reader().List(ctx, list); err != nil {
		return 0, err
	}
	count := 0
	for i := range list.Items {
		switch list.Items[i].Status.Phase {
		case corev1alpha1.AutoRemediationPhaseInProgress, corev1alpha1.AutoRemediationPhaseCompleted,
			corev1alpha1.AutoRemediationPending, corev1alpha1.AutoRemediationPhaseRollingBack:
			// Ignore Mutations this controller did not write the status of.
			if list.Items[i].UID != self.UID && list.Items[i].Status.PatchHash != "" {
				count++
			}
		}
	}
	return count, nil
}

func (r *MutationReconciler) apply(ctx context.Context, m *corev1alpha1.Mutation, settings corev1alpha1.AutoRemediation, target *unstructured.Unstructured) (ctrl.Result, error) {
	s := &m.Status
	if s.ProposedImage == "" || s.CurrentImage == "" {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, "Created by an earlier version of the operator")
	}
	image, err := remediation.CurrentImage(target, s.Container)
	if err != nil {
		return ctrl.Result{}, err
	}
	if image != s.ProposedImage { // otherwise an earlier reconcile applied it already
		if unauthorized(m, settings, target) != "" {
			s.Attempts--
			return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseProposed, "Authorization changed before the change was applied", nextPhaseDelay)
		}
		err := remediation.Apply(ctx, r.executor(), target, remediation.Change{
			UID: m.Spec.ResourceRef.UID, Container: s.Container, From: s.CurrentImage, To: s.ProposedImage,
			AllowedRepositories: settings.AllowedRepositories,
		})
		var rejected *remediation.RejectedError
		switch {
		case errors.As(err, &rejected):
			s.Attempts--
			return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseNotStarted, rejected.Error(), nextPhaseDelay)
		case apierrors.IsInvalid(err) || apierrors.IsForbidden(err):
			// A concurrent update fails the test operation, which also reports
			// Invalid. That is no failed attempt; look at the new object instead.
			latest := target.DeepCopy()
			if getErr := r.reader().Get(ctx, client.ObjectKeyFromObject(target), latest); getErr != nil {
				return ctrl.Result{}, client.IgnoreNotFound(getErr)
			}
			if latest.GetResourceVersion() != target.GetResourceVersion() {
				return ctrl.Result{RequeueAfter: nextPhaseDelay}, nil
			}
			return r.attemptFailed(ctx, m, settings, "Not applied: "+err.Error())
		case err != nil:
			return r.retry(ctx, m, err)
		}
	}
	now := metav1.Now()
	s.AppliedAt = &now
	return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseCompleted, "Applied", nextPhaseDelay)
}

func (r *MutationReconciler) verify(ctx context.Context, m *corev1alpha1.Mutation, settings corev1alpha1.AutoRemediation, target *unstructured.Unstructured) (ctrl.Result, error) {
	s := &m.Status
	if s.ProposedImage == "" || s.AppliedAt == nil {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, "Created by an earlier version of the operator")
	}
	image, err := remediation.CurrentImage(target, s.Container)
	if err != nil {
		return ctrl.Result{}, err
	}
	if image != s.ProposedImage {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, "The image was changed by someone else during verification")
	}
	healthy, failed, err := remediation.Healthy(ctx, r.reader(), target, s.Container, image, *s.AppliedAt)
	if err != nil {
		return ctrl.Result{}, err
	}
	if healthy {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationPhaseSuccessful, "Successful")
	}
	// A CronJob proves itself at its next run, which can be far away.
	expired := target.GetKind() != "CronJob" && time.Since(s.AppliedAt.Time) >= settings.EffectiveVerificationTimeout()
	if failed || expired {
		return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseRollingBack, "Did not become healthy; rolling back", nextPhaseDelay)
	}
	return r.move(ctx, m, corev1alpha1.AutoRemediationPending, "Verifying the rollout", verifyInterval)
}

func (r *MutationReconciler) rollBack(ctx context.Context, m *corev1alpha1.Mutation, settings corev1alpha1.AutoRemediation, target *unstructured.Unstructured) (ctrl.Result, error) {
	s := &m.Status
	image, err := remediation.CurrentImage(target, s.Container)
	if err != nil {
		return ctrl.Result{}, err
	}
	switch image {
	case s.ProposedImage:
		err := remediation.Apply(ctx, r.executor(), target, remediation.Change{
			UID: m.Spec.ResourceRef.UID, Container: s.Container, From: s.ProposedImage, To: s.CurrentImage, Restore: true,
		})
		if err != nil {
			return r.retry(ctx, m, err)
		}
	case s.CurrentImage: // already rolled back
	default:
		return r.finish(ctx, m, corev1alpha1.AutoRemediationAborted, "The image was changed by someone else before the rollback")
	}
	return r.attemptFailed(ctx, m, settings, fmt.Sprintf("Rolled back: %s did not become healthy", s.ProposedImage))
}

// attemptFailed schedules another attempt, or gives up after the last one.
func (r *MutationReconciler) attemptFailed(ctx context.Context, m *corev1alpha1.Mutation, settings corev1alpha1.AutoRemediation, message string) (ctrl.Result, error) {
	s := &m.Status
	if s.AppliedAt != nil && !slices.Contains(s.FailedImages, s.ProposedImage) {
		s.FailedImages = append(s.FailedImages, s.ProposedImage)
	}
	if s.Attempts >= settings.EffectiveMaxAttempts() {
		return r.finish(ctx, m, corev1alpha1.AutoRemediationPhaseFailed, message)
	}
	cooldown := settings.EffectiveCooldown()
	next := metav1.NewTime(time.Now().Add(cooldown))
	s.NextAttemptAt = &next
	return r.move(ctx, m, corev1alpha1.AutoRemediationPhaseNotStarted, message, cooldown)
}

func (r *MutationReconciler) move(ctx context.Context, m *corev1alpha1.Mutation, phase corev1alpha1.AutoRemediationPhase, message string, after time.Duration) (ctrl.Result, error) {
	if m.Status.Phase == phase && m.Status.Message == message {
		return ctrl.Result{RequeueAfter: after}, nil
	}
	m.Status.Phase, m.Status.Message = phase, message
	if err := r.Status().Update(ctx, m); err != nil {
		return ctrl.Result{}, fmt.Errorf("record phase %d: %w", phase, err)
	}
	mutationControllerLog.Info(message, "mutation", client.ObjectKeyFromObject(m), "phase", phase,
		"target", m.Spec.ResourceRef.Kind+"/"+m.Spec.ResourceRef.Namespace+"/"+m.Spec.ResourceRef.Name,
		"from", m.Status.CurrentImage, "to", m.Status.ProposedImage)
	return ctrl.Result{RequeueAfter: after}, nil
}

// wait keeps the phase and explains what the Mutation is waiting for.
func (r *MutationReconciler) wait(ctx context.Context, m *corev1alpha1.Mutation, message string, after time.Duration) (ctrl.Result, error) {
	return r.move(ctx, m, m.Status.Phase, message, after)
}

func (r *MutationReconciler) finish(ctx context.Context, m *corev1alpha1.Mutation, phase corev1alpha1.AutoRemediationPhase, message string) (ctrl.Result, error) {
	if _, err := r.move(ctx, m, phase, message, 0); err != nil {
		return ctrl.Result{}, err
	}
	if r.MetricsBuilder != nil {
		if outcomes := r.MetricsBuilder.GetCounterVec("k8sgpt_remediation_outcomes_total"); outcomes != nil {
			outcomes.WithLabelValues(outcome(m), m.Spec.ResourceRef.Kind, m.Status.ProposalSource).Inc()
		}
	}
	return ctrl.Result{}, nil
}

func outcome(m *corev1alpha1.Mutation) string {
	switch {
	case m.Status.Phase == corev1alpha1.AutoRemediationPhaseSuccessful && m.Status.AppliedAt != nil:
		return "fixed"
	case m.Status.Phase == corev1alpha1.AutoRemediationPhaseSuccessful:
		return "resolved"
	case m.Status.Phase == corev1alpha1.AutoRemediationPhaseFailed:
		return "failed"
	}
	return "declined"
}

// retry records a temporary error and returns it, for exponential back-off.
func (r *MutationReconciler) retry(ctx context.Context, m *corev1alpha1.Mutation, cause error) (ctrl.Result, error) {
	if _, err := r.wait(ctx, m, "Retrying: "+cause.Error(), 0); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, cause
}

// findingText returns the analyzer errors, with names masked when requested.
func findingText(result *corev1alpha1.Result, anonymize bool) string {
	var texts []string
	for _, failure := range result.Spec.Error {
		text := failure.Text
		if anonymize {
			for _, sensitive := range failure.Sensitive {
				if sensitive.Unmasked != "" {
					text = strings.ReplaceAll(text, sensitive.Unmasked, sensitive.Masked)
				}
			}
		}
		texts = append(texts, text)
	}
	return strings.Join(texts, "\n")
}

func (r *MutationReconciler) reader() client.Reader {
	if r.APIReader != nil {
		return r.APIReader
	}
	return r.Client
}

func (r *MutationReconciler) executor() client.Writer {
	if r.Executor != nil {
		return r.Executor
	}
	return r.Client
}

// restarted passes updates that start a finished Mutation again. Other status
// updates must not trigger a reconcile, or back-off has no effect.
var restarted = predicate.Funcs{
	CreateFunc:  func(event.CreateEvent) bool { return false },
	DeleteFunc:  func(event.DeleteEvent) bool { return false },
	GenericFunc: func(event.GenericEvent) bool { return false },
	UpdateFunc: func(e event.UpdateEvent) bool {
		before, ok1 := e.ObjectOld.(*corev1alpha1.Mutation)
		after, ok2 := e.ObjectNew.(*corev1alpha1.Mutation)
		return ok1 && ok2 && finished(before) && !finished(after)
	},
}

// SetupWithManager sets up the controller with the Manager.
func (r *MutationReconciler) SetupWithManager(mgr ctrl.Manager) error {
	metrics.Registry.MustRegister(
		// Set by the K8sGPT controller, but owned by this one.
		r.MetricsBuilder.GetGaugeVec("k8sgpt_mutations_count"),
		r.MetricsBuilder.GetCounterVec("k8sgpt_remediation_outcomes_total"),
	)
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1alpha1.Mutation{}, builder.WithPredicates(predicate.Or(predicate.GenerationChangedPredicate{}, restarted))).
		Named("mutation").
		Complete(r)
}
