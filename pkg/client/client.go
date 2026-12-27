/*
Copyright 2023 The K8sGPT Authors.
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

package client

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	rpc "buf.build/gen/go/k8sgpt-ai/k8sgpt/grpc/go/schema/v1/schemav1grpc"
	"github.com/k8sgpt-ai/k8sgpt-operator/api/v1alpha1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// This is the client for communicating with the K8sGPT in cluster deployment
type Client struct {
	Conn *grpc.ClientConn
}

func (c *Client) Close() error {
	return c.Conn.Close()
}

// GetServerQueryServiceClient returns a new ServerQueryServiceClient
func (c *Client) GetServerQueryServiceClient() rpc.ServerQueryServiceClient {
	return rpc.NewServerQueryServiceClient(c.Conn)
}

func NewClient(address string) (*Client, error) {
	// Connect to the K8sGPT server and create a new client.
	// The connection is reused. When the node of the pod is lost, nothing closes it, and without
	// keepalive the next analysis hangs for about 16 minutes. The server allows one ping in 5 minutes.
	conn, err := grpc.Dial(address, grpc.WithInsecure(),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{Time: 5 * time.Minute, Timeout: 20 * time.Second}))
	if err != nil {
		return nil, fmt.Errorf("failed to create context: %v", err)
	}
	client := &Client{Conn: conn}

	return client, nil
}

func GenerateAddress(ctx context.Context, cli client.Client, k8sgptConfig *v1alpha1.K8sGPT) (string, error) {
	logger := log.Log.WithName("GenerateAddress")
	var address string
	var ip net.IP

	if os.Getenv("LOCAL_MODE") != "" {
		address = "localhost:8080"
	} else {
		// Get service IP and port for k8sgpt-deployment
		svc := &corev1.Service{}
		err := cli.Get(ctx, client.ObjectKey{Namespace: k8sgptConfig.Namespace,
			Name: k8sgptConfig.Name}, svc)
		if err != nil {
			return "", err
		}
		ip = net.ParseIP(svc.Spec.ClusterIP)
		if ip.To4() != nil {
			address = fmt.Sprintf("%s:%d", svc.Spec.ClusterIP, svc.Spec.Ports[0].Port)
		} else {
			address = fmt.Sprintf("[%s]:%d", svc.Spec.ClusterIP, svc.Spec.Ports[0].Port)
		}
	}

	logger.Info("Creating new client", "address", address)
	// Test if the port is open
	conn, err := net.DialTimeout("tcp", address, 1*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	logger.Info("Connection established between address and localhost", "address", address, "timeoutSeconds", 1)
	logger.Info("Remote Address", "remoteAddr", conn.RemoteAddr().String())

	return address, nil
}
