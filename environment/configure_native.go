//go:build windows || darwin

package environment

import (
	"context"
	"errors"

	"github.com/moby/moby/client"
)

func Docker() (*client.Client, error) { return nil, errors.New("Docker is unavailable in native mode") }

func ConfigureDocker(ctx context.Context) error {
	return nil
}
