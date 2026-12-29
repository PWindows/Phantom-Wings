//go:build windows || darwin

package server

import (
	"path/filepath"

	"github.com/pwindows/phantom-wings/config"
	"github.com/pwindows/phantom-wings/environment"
	"github.com/pwindows/phantom-wings/environment/native"
	"github.com/pwindows/phantom-wings/remote"
)

func defaultEnvironmentFactory(s *Server, cfg *environment.Configuration) (environment.ProcessEnvironment, error) {
	var stop remote.ProcessStopConfiguration
	if pc := s.ProcessConfiguration(); pc != nil {
		stop = pc.Stop
	}
	return native.New(s.ID(), &native.Metadata{
		Image:      s.Config().Container.Image,
		WorkingDir: filepath.Join(config.Get().System.Data, s.ID()),
		Stop:       stop,
	}, cfg)
}
