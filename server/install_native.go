//go:build windows || darwin

package server

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"emperror.dev/errors"

	"github.com/pwindows/phantom-wings/config"

	"github.com/pwindows/phantom-wings/remote"
	"github.com/pwindows/phantom-wings/system"
)

type InstallationProcess struct {
	Server *Server
	Script *remote.InstallationScript
}

func NewInstallationProcess(s *Server, script *remote.InstallationScript) (*InstallationProcess, error) {
	return &InstallationProcess{Script: script, Server: s}, nil
}

func (ip *InstallationProcess) Run() error {
	if err := ip.BeforeExecute(); err != nil {
		return err
	}

	if err := ip.Execute(); err != nil {
		return err
	}
	return nil
}

func (ip *InstallationProcess) tempDir() string {
	return filepath.Join(config.Get().System.TmpDirectory, ip.Server.ID())
}

func (ip *InstallationProcess) writeScriptToDisk() error {
	if err := os.MkdirAll(ip.tempDir(), 0o700); err != nil {
		return errors.WithMessage(err, "could not create temporary directory for install process")
	}
	scriptName := "install.sh"
	if runtime.GOOS == "windows" {
		scriptName = "install.bat"
	}
	f, err := os.OpenFile(filepath.Join(ip.tempDir(), scriptName), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return errors.WithMessage(err, "failed to write server installation script to disk")
	}
	defer f.Close()
	script := strings.ReplaceAll(ip.Script.Script, "\r\n", "\n")
	if _, err := io.Copy(f, strings.NewReader(script)); err != nil {
		return err
	}
	return nil
}

func (ip *InstallationProcess) BeforeExecute() error {
	if err := ip.writeScriptToDisk(); err != nil {
		return err
	}
	return nil
}

func (ip *InstallationProcess) Execute() error {
	if _, err := ip.Server.EnsureDataDirectoryExists(); err != nil {
		return err
	}

	defer func() {
		_ = os.RemoveAll(ip.tempDir())
	}()

	scriptName := filepath.Join(ip.tempDir(), "install.sh")
	shell := "/bin/sh"
	args := []string{scriptName}
	if runtime.GOOS == "windows" {
		shell = "cmd"
		args = []string{"/C", filepath.Join(ip.tempDir(), "install.bat")}
	}

	cmd := exec.Command(shell, args...)
	cmd.Dir = ip.Server.Filesystem().Path()
	cmd.Env = append(os.Environ(), ip.Server.GetEnvironmentVariables()...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	ip.Server.Events().Publish(DaemonMessageEvent, "Starting installation process, this could take a few minutes...")
	if err := cmd.Start(); err != nil {
		return errors.Wrap(err, "install: failed to start installation process")
	}

	multi := io.MultiReader(stdout, stderr)
	go func() {
		_ = system.ScanReader(multi, ip.Server.Sink(system.InstallSink).Push)
	}()

	if err := cmd.Wait(); err != nil {
		return errors.Wrap(err, "install: installation script failed")
	}

	ip.Server.Events().Publish(DaemonMessageEvent, "Installation process completed.")
	return nil
}
