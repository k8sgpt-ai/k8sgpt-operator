package sinks

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
)

type ISink interface {
	Configure(config v1alpha1.K8sGPT, c Client, sinkSecretValue string)
	Emit(results v1alpha1.ResultSpec) error
}

func NewSink(sinkType string) ISink {
	switch sinkType {
	case "slack":
		return &SlackSink{}
	//Introduce more Sink Providers
	case "mattermost":
		return &MattermostSink{}
	case "cloudevents":
		return &CloudEventsSink{}
	default:
		return &SlackSink{}
	}
}

// reportText returns the text to report for a Result: the details from the AI
// backend or, when there are none because AI is disabled, the error texts.
func reportText(results v1alpha1.ResultSpec) string {
	if results.Details != "" {
		return results.Details
	}
	var text strings.Builder
	for i, v := range results.Error {
		fmt.Fprintf(&text, "%d. %s\n", i+1, v.Text)
	}
	return text.String()
}

type Client struct {
	hclient *http.Client
}

func NewClient(timeout time.Duration) *Client {
	client := &http.Client{
		Timeout: timeout,
	}
	return &Client{
		hclient: client,
	}
}
