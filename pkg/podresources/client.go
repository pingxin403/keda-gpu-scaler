/*
Copyright 2026 The keda-gpu-scaler Authors.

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

// Package agent serves this node's GPU metrics over gRPC for a remote
// Package podresources reads the kubelet PodResources API to learn which pod
// container holds which device.
package podresources

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// DefaultSocketPath is where the kubelet exposes the API by default.
const DefaultSocketPath = "/var/lib/kubelet/pod-resources/kubelet.sock"

// Assignment is one device held by one container. The device key is the ID the
// kubelet records, normally the GPU UUID.
type Assignment struct {
	Namespace string
	Pod       string
	Container string
}

// Client talks to the kubelet over its unix socket.
type Client struct {
	conn *grpc.ClientConn
	api  PodResourcesListerClient
}

// Dial connects to the kubelet's PodResources socket. The connection is lazy,
// so an unreachable socket surfaces when Assignments is called.
func Dial(socketPath string) (*Client, error) {
	conn, err := grpc.NewClient("unix://"+socketPath, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn, api: NewPodResourcesListerClient(conn)}, nil
}

// Assignments maps each device ID to the container holding it.
func (c *Client) Assignments(ctx context.Context) (map[string]Assignment, error) {
	resp, err := c.api.List(ctx, &ListPodResourcesRequest{})
	if err != nil {
		return nil, err
	}

	out := make(map[string]Assignment)
	for _, pod := range resp.GetPodResources() {
		for _, container := range pod.GetContainers() {
			for _, device := range container.GetDevices() {
				for _, id := range device.GetDeviceIds() {
					out[id] = Assignment{Namespace: pod.GetNamespace(), Pod: pod.GetName(), Container: container.GetName()}
				}
			}
		}
	}
	return out, nil
}

// Close releases the connection.
func (c *Client) Close() error { return c.conn.Close() }
