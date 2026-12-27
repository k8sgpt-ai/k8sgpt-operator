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
	"net"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
)

// When the node of the pod is lost, data on the reused connection is never confirmed. The kernel has
// to give it up soon (TCP_USER_TIMEOUT), not only after its own limit of about 16 minutes.
func TestNewClientGivesUpLostConnections(t *testing.T) {
	const tcpUserTimeout = 0x12 // TCP_USER_TIMEOUT is not in package syscall

	lis, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	server := grpc.NewServer()
	go func() { _ = server.Serve(lis) }()
	defer server.Stop()

	c, err := NewClient(lis.Addr().String())
	require.NoError(t, err)
	defer func() { _ = c.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c.Conn.Connect()
	for state := c.Conn.GetState(); state != connectivity.Ready; state = c.Conn.GetState() {
		require.True(t, c.Conn.WaitForStateChange(ctx, state), "no connection, state %v", state)
	}

	// Find the socket of the client: the one that is connected to the port of the listener.
	files, err := os.ReadDir("/proc/self/fd")
	require.NoError(t, err)
	found := false
	for _, file := range files {
		fd, err := strconv.Atoi(file.Name())
		require.NoError(t, err)
		peer, err := syscall.Getpeername(fd)
		if err != nil {
			continue
		}
		if peer, ok := peer.(*syscall.SockaddrInet4); !ok || peer.Port != lis.Addr().(*net.TCPAddr).Port {
			continue
		}
		found = true
		timeout, err := syscall.GetsockoptInt(fd, syscall.IPPROTO_TCP, tcpUserTimeout)
		require.NoError(t, err)
		require.Equal(t, 20*time.Second, time.Duration(timeout)*time.Millisecond)
	}
	require.True(t, found, "socket of the client not found")
}
