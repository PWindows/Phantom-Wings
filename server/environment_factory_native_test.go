//go:build windows || darwin

package server

import (
	"testing"

	"github.com/pwindows/phantom-wings/environment"
	"github.com/pwindows/phantom-wings/environment/native"
)

func TestDefaultNativeEnvironment(t *testing.T) {
	s := newConfiguredServer(t)
	cfg := &environment.Configuration{}
	env, err := defaultEnvironmentFactory(s, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := env.(*native.Environment); !ok || env.Config() != cfg || env.State() != environment.ProcessOfflineState {
		t.Fatalf("unexpected default process environment: %T, state %q", env, env.State())
	}
}
