package server

import (
	"github.com/pwindows/phantom-wings/environment"
	"github.com/pwindows/phantom-wings/environment/docker"
)

// DockerEnvironmentFactory is the default EnvironmentFactory. It creates a
// Docker environment using the server's configured container image.
func DockerEnvironmentFactory(s *Server, cfg *environment.Configuration) (environment.ProcessEnvironment, error) {
	meta := docker.Metadata{
		Image: s.Config().Container.Image,
	}
	return docker.New(s.ID(), &meta, cfg)
}

// The Docker environment must keep satisfying the optional interfaces, as the
// type assertions on them would otherwise silently stop matching.
var (
	_ ImageAndStopConfigurable = (*docker.Environment)(nil)
	_ Attachable               = (*docker.Environment)(nil)
)

var defaultEnvironmentFactory = DockerEnvironmentFactory
