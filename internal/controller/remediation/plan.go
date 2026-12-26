package remediation

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/k8sgpt-ai/k8sgpt-operator/internal/controller/remediation/policy"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Outcome is the result of planning.
type Outcome int

const (
	// OutcomeHealthy means no container of the target fails to pull its image.
	OutcomeHealthy Outcome = iota
	// OutcomeDecline means there is no safe change. Retrying does not help.
	OutcomeDecline
	// OutcomePropose means Plan holds an allowed change.
	OutcomePropose
)

// Plan is one proposed image replacement, or the reason there is none.
type Plan struct {
	Outcome      Outcome
	Reason       string
	Finding      Finding
	Candidate    Candidate
	ManualOnly   string
	ChangedPaths []string
	Hash         string
}

// Planner proposes image repairs. Errors it returns are temporary.
type Planner struct {
	Reader   client.Reader
	Registry Registry // nil disables registry lookups
	Model    Model    // nil when AI is disabled
}

// Request describes one planning run. FindingText is untrusted.
type Request struct {
	Target              *unstructured.Unstructured
	FindingText         string
	AllowedRepositories []string
	ExcludedImages      []string
}

func (p Planner) Plan(ctx context.Context, request Request) (Plan, error) {
	findings, err := Diagnose(ctx, p.Reader, request.Target)
	if err != nil {
		return Plan{}, err
	}
	if len(findings) == 0 {
		return Plan{Outcome: OutcomeHealthy, Reason: "no container fails to pull its image"}, nil
	}
	plan := Plan{Outcome: OutcomeDecline, Finding: findings[0], ManualOnly: policy.ManualOnly(request.Target)}
	if len(findings) > 1 {
		plan.Reason = fmt.Sprintf("%d containers cannot pull their image; only a single change is supported", len(findings))
		return plan, nil
	}
	switch plan.Finding.Cause {
	case CauseAccess:
		plan.Reason = "the registry denied access; check the imagePullSecrets"
		return plan, nil
	case CauseRegistry:
		plan.Reason = "the registry is unavailable or rate limited"
		return plan, nil
	}

	options, decline, err := candidates(ctx, p.Reader, p.Registry, request.Target, plan.Finding, request.AllowedRepositories, request.ExcludedImages)
	if err != nil {
		return Plan{}, err
	}
	if decline != "" {
		plan.Reason = decline
		return plan, nil
	}
	if len(options) == 0 {
		plan.Reason = "no allowed image is known to exist"
		return plan, nil
	}
	if options[0].Source == SourceHealthyRevision {
		// The last working image is a better answer than any guess.
		plan.Candidate = options[0]
	} else {
		if p.Model == nil {
			plan.Reason = "no healthy revision to return to, and AI is disabled"
			return plan, nil
		}
		chosen, err := choose(ctx, p.Model, plan.Finding, request.FindingText, options)
		if err != nil {
			return Plan{}, fmt.Errorf("query AI backend: %w", err)
		}
		if chosen == nil {
			plan.Reason = "the model found no suitable image"
			return plan, nil
		}
		plan.Candidate = *chosen
	}

	decision, err := evaluate(request.Target, Change{
		UID: request.Target.GetUID(), Container: plan.Finding.Container, From: plan.Finding.Image, To: plan.Candidate.Image,
		AllowedRepositories: request.AllowedRepositories,
	})
	if err != nil {
		return Plan{}, err
	}
	for _, change := range decision.Changes {
		plan.ChangedPaths = append(plan.ChangedPaths, change.Path)
	}
	if !decision.Allowed {
		plan.Reason = "policy: " + decision.Reason
		return plan, nil
	}
	plan.Outcome = OutcomePropose
	plan.Hash = PatchHash(request.Target, plan.Finding.Container, plan.Finding.Image, plan.Candidate.Image)
	return plan, nil
}

// PatchHash identifies a change by what it does. It ignores the resource
// version, so status updates and scaling do not invalidate an approval.
func PatchHash(target *unstructured.Unstructured, container, from, to string) string {
	data, _ := json.Marshal([]string{target.GetAPIVersion(), target.GetKind(), target.GetNamespace(), target.GetName(), string(target.GetUID()), container, from, to})
	return fmt.Sprintf("%x", sha256.Sum256(data))[:32]
}

// Change replaces the image From with To in one container.
type Change struct {
	UID                 types.UID
	Container           string
	From, To            string
	AllowedRepositories []string
	Restore             bool // see policy.Input
}

func evaluate(live *unstructured.Unstructured, change Change) (policy.Decision, error) {
	proposed, err := withImage(live, change.Container, change.To)
	if err != nil {
		return policy.Decision{}, err
	}
	return policy.Evaluate(policy.Input{
		Live: live, Proposed: proposed, UID: change.UID, CurrentImage: change.From,
		AllowedRepositories: change.AllowedRepositories, Restore: change.Restore,
	}), nil
}

// Apply patches live with change, if the policy allows it.
func Apply(ctx context.Context, writer client.Writer, live *unstructured.Unstructured, change Change) error {
	decision, err := evaluate(live, change)
	if err != nil {
		return err
	}
	if !decision.Allowed {
		return &RejectedError{Reason: decision.Reason}
	}
	// The test operation makes a concurrent update fail the patch instead of
	// applying a decision made for an older object.
	operations := append([]policy.PatchOperation{{Op: "test", Path: "/metadata/resourceVersion", Value: live.GetResourceVersion()}}, decision.Patch...)
	data, err := json.Marshal(operations)
	if err != nil {
		return err
	}
	patch := client.RawPatch(types.JSONPatchType, data)
	owner := client.FieldOwner("k8sgpt-remediator")
	// Dry-run first, so admission and schema errors surface without a change.
	if err := writer.Patch(ctx, live.DeepCopy(), patch, client.DryRunAll, owner); err != nil {
		return fmt.Errorf("dry-run: %w", err)
	}
	return writer.Patch(ctx, live.DeepCopy(), patch, owner)
}

// RejectedError reports that the policy refused a change.
type RejectedError struct{ Reason string }

func (e *RejectedError) Error() string { return "policy: " + e.Reason }
