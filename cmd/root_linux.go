package cmd

import (
	"context"
	"strings"

	"github.com/apex/log"
	"github.com/moby/moby/client"
)

func isDockerSnap() bool {
	cli, err := client.New(client.FromEnv)
	if err != nil {
		log.Fatalf("Unable to initialize Docker client: %s", err)
	}

	defer cli.Close() // Close the client when the function returns (should not be needed, but just to be safe)

	info, err := cli.Info(context.Background(), client.InfoOptions{})
	if err != nil {
		log.Fatalf("Unable to get Docker info: %s", err)
	}

	// Check if Docker root directory contains '/var/snap/docker'
	return strings.Contains(info.Info.DockerRootDir, "/var/snap/docker")
}
