package shared

import (
	"testing"

	"k8s.io/apimachinery/pkg/types"
)

func TestQueryServersAreKeptPerResource(t *testing.T) {
	a, b := types.NamespacedName{Namespace: "a", Name: "k"}, types.NamespacedName{Namespace: "b", Name: "k"}
	SetQueryServer(a, QueryServer{Backend: "openai"})
	SetQueryServer(b, QueryServer{Backend: "localai"})
	if got, ok := GetQueryServer(a); !ok || got.Backend != "openai" {
		t.Fatalf("server a = %v, %v", got, ok)
	}
	SetQueryServer(a, QueryServer{Backend: "google"})
	if got, _ := GetQueryServer(a); got.Backend != "google" {
		t.Fatalf("replaced server a = %v", got)
	}
	DeleteQueryServer(a)
	if _, ok := GetQueryServer(a); ok {
		t.Fatal("server a still registered after delete")
	}
	if got, ok := GetQueryServer(b); !ok || got.Backend != "localai" {
		t.Fatalf("server b = %v, %v", got, ok)
	}
}
