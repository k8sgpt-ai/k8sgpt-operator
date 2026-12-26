package remediation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	rpc "buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go/schema/v1/schemav1grpc"
	schemav1 "buf.build/gen/go/k8sgpt-ai/k8sgpt/protocolbuffers/go/schema/v1"
	"github.com/k8sgpt-ai/k8sgpt-operator/internal/prompts"
)

const queryTimeout = 90 * time.Second

// maxFindingText bounds the untrusted finding text in the prompt.
const maxFindingText = 2000

// Model answers a prompt.
type Model interface {
	Ask(ctx context.Context, prompt string) (string, error)
}

// ServerModel asks the AI backend of a K8sGPT server.
type ServerModel struct {
	Client  rpc.ServerQueryServiceClient
	Backend string
}

func (m ServerModel) Ask(ctx context.Context, prompt string) (string, error) {
	if m.Client == nil {
		return "", errors.New("the K8sGPT server is not ready")
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	response, err := m.Client.Query(ctx, &schemav1.QueryRequest{Backend: m.Backend, Query: prompt})
	if err != nil {
		return "", err
	}
	// The server reports backend failures, such as rate limits, in the body.
	if message := response.GetError().GetMessage(); message != "" {
		return "", errors.New(message)
	}
	return response.GetResponse(), nil
}

// choose lets the model pick one candidate. It returns nil when the model
// declines or answers anything other than a listed number, so the model can
// never introduce an image of its own.
func choose(ctx context.Context, model Model, finding Finding, text string, options []Candidate) (*Candidate, error) {
	if len(text) > maxFindingText {
		text = strings.ToValidUTF8(text[:maxFindingText], "")
	}
	var list strings.Builder
	for i, option := range options {
		fmt.Fprintf(&list, "%d. %s (%s)\n", i+1, option.Image, option.Source)
	}
	answer, err := model.Ask(ctx, fmt.Sprintf(prompts.ImageChoice, finding.Container, finding.Image, finding.Reason, text, list.String()))
	if err != nil {
		return nil, err
	}
	answer = strings.TrimSpace(answer)
	answer = strings.TrimPrefix(strings.TrimPrefix(answer, "```json"), "```")
	answer = strings.TrimSpace(strings.TrimSuffix(answer, "```"))
	choice := struct {
		Choice int `json:"choice"`
	}{}
	if json.Unmarshal([]byte(answer), &choice) != nil || choice.Choice < 1 || choice.Choice > len(options) {
		return nil, nil
	}
	return &options[choice.Choice-1], nil
}
