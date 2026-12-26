// Package shared passes the connection of each K8sGPT server from the K8sGPT
// controller to the mutation controller.
package shared

import (
	"sync"

	rpc "buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go/schema/v1/schemav1grpc"
	"k8s.io/apimachinery/pkg/types"
)

// QueryServer is the query endpoint of one K8sGPT resource.
type QueryServer struct {
	Client  rpc.ServerQueryServiceClient
	Backend string
}

var (
	lock    sync.RWMutex
	servers = map[types.NamespacedName]QueryServer{}
)

// SetQueryServer registers the server of the K8sGPT resource key. Servers are
// kept apart, so one resource never uses the AI backend of another.
func SetQueryServer(key types.NamespacedName, server QueryServer) {
	lock.Lock()
	defer lock.Unlock()
	servers[key] = server
}

// GetQueryServer returns the server registered for key.
func GetQueryServer(key types.NamespacedName) (QueryServer, bool) {
	lock.RLock()
	defer lock.RUnlock()
	server, ok := servers[key]
	return server, ok
}

// DeleteQueryServer forgets the server of a deleted K8sGPT resource.
func DeleteQueryServer(key types.NamespacedName) {
	lock.Lock()
	defer lock.Unlock()
	delete(servers, key)
}
