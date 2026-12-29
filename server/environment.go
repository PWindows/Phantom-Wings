package server

import (
	"github.com/pwindows/phantom-wings/environment"
	"github.com/pwindows/phantom-wings/remote"
)

// EnvironmentFactory builds the process environment that runs a server. The
// default uses Docker on Linux and native processes on Windows and macOS. Alternatives can
// be registered on the server manager with WithEnvironmentFactory so that Wings
// can be embedded into daemons that run server processes elsewhere.
type EnvironmentFactory func(s *Server, cfg *environment.Configuration) (environment.ProcessEnvironment, error)

// ImageAndStopConfigurable is implemented by environments that need to be told
// about the container image and the stop configuration of the server whenever
// the server configuration is synced with the Panel.
type ImageAndStopConfigurable interface {
	SetImage(string)
	SetStopConfiguration(remote.ProcessStopConfiguration)
}

// Attachable is implemented by environments that need to be attached to a
// process stream before commands can be sent to it.
type Attachable interface {
	IsAttached() bool
}
