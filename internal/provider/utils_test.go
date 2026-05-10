// Copyright (c) HashiCorp, Inc.

package provider

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

func startCouch(cli *client.Client, ctx context.Context, tag string) string {
	image_tag := fmt.Sprintf("docker.io/library/couchdb:%s", tag)
	_, err := cli.ImagePull(ctx, image_tag, image.PullOptions{})
	if err != nil {
		log.Fatal(err)
	}
	port := nat.Port("5984/tcp")
	resp, err := cli.ContainerCreate(
		ctx,
		&container.Config{
			Image: image_tag,
			Env: []string{
				"COUCHDB_USER=admin",
				"COUCHDB_PASSWORD=password",
			},
			ExposedPorts: nat.PortSet{
				port: struct{}{},
			},
		},
		&container.HostConfig{
			PortBindings: nat.PortMap{
				port: []nat.PortBinding{
					{HostIP: "127.0.0.1", HostPort: "5984"},
				},
			},
		}, nil, nil, "",
	)
	if err != nil {
		log.Fatal(err)
	}
	containerID := resp.ID

	if err := cli.ContainerStart(ctx, containerID, container.StartOptions{}); err != nil {
		log.Fatal(err)
	}
	return containerID
}

func stopCouch(cli *client.Client, ctx context.Context, containerID string) {
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	// Stop: ignore "already stopped" errors.
	stopTimeout := 10 // seconds (Docker API expects *int in seconds)
	if err := cli.ContainerStop(cctx, containerID, container.StopOptions{Timeout: &stopTimeout}); err != nil {
		log.Printf("cleanup: stop container %s: %v", containerID[:12], err)
	}

	// Remove: Force=true handles cases where it’s still running.
	if err := cli.ContainerRemove(cctx, containerID, container.RemoveOptions{Force: true, RemoveVolumes: true}); err != nil {
		log.Printf("cleanup: remove container %s: %v", containerID[:12], err)
	}
}

func TestMain(m *testing.M) {
	ctx := context.Background()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}
	id := startCouch(cli, ctx, "latest")
	exitCode := m.Run()
	stopCouch(cli, ctx, id)
	os.Exit(exitCode)
}
