package server

import (
	"sort"
	"strings"
	"time"

	"emperror.dev/errors"

	"github.com/pwindows/phantom-wings/environment"
	"github.com/pwindows/phantom-wings/remote"
	"github.com/pwindows/phantom-wings/system"
)

// Install executes the installation stack for a server process. Bubbles any
// errors up to the calling function which should handle contacting the panel to
// notify it of the server state.
//
// Pass true as the first argument in order to execute a server sync before the
// process to ensure the latest information is used.
func (s *Server) Install() error {
	return s.install(false)
}

func (s *Server) install(reinstall bool) error {
	// Claim the install slot before running anything or touching state. If the
	// server is being transferred or restored, or is already installing, do not
	// run the install or its completion handling: marking the environment offline
	// here could let a concurrent restore truncate files while the container runs.
	if !s.startLifecycle(s.installing) {
		// The server is busy with another lifecycle operation. Report an
		// unsuccessful install so the Panel gets a terminal outcome for the request
		// (it has already been answered with a 202), but do not mark the environment
		// offline or publish the completed event, which a concurrent restore could
		// trust and then truncate files while the container is still running.
		s.Log().Warn("refusing install: another installation, transfer, or restore is already in progress")
		if serr := s.SyncInstallState(false, reinstall); serr != nil {
			s.Log().WithField("error", serr).Warn("failed to notify the Panel that the install was refused")
		}
		return errors.New("install: another installation, transfer, or restore is already in progress for this server")
	}
	defer s.installing.Store(false)

	var err error
	if !s.Config().SkipEggScripts {
		// Send the start event so the Panel can automatically update. We don't
		// send this unless the process is actually going to run, otherwise all
		// sorts of weird rapid UI behavior happens since there isn't an actual
		// install process being executed.
		s.Events().Publish(InstallStartedEvent, "")

		err = s.internalInstall()
	} else {
		s.Log().Info("server configured to skip running installation scripts for this egg, not executing process")
	}

	s.Log().WithField("was_successful", err == nil).Debug("notifying panel of server install state")
	if serr := s.SyncInstallState(err == nil, reinstall); serr != nil {
		l := s.Log().WithField("was_successful", err == nil)

		// If the request was successful but there was an error with this request,
		// attach the error to this log entry. Otherwise, ignore it in this log
		// since whatever is calling this function should handle the error and
		// will end up logging the same one.
		if err == nil {
			l = l.WithField("error", serr)
		}

		l.Warn("failed to notify panel of server install state")
	}

	// Ensure that the server is marked as offline at this point, otherwise you
	// end up with a blank value which is a bit confusing.
	s.Environment.SetState(environment.ProcessOfflineState)

	// Push an event to the websocket, so we can auto-refresh the information in
	// the panel once the installation is completed.
	s.Events().Publish(InstallCompletedEvent, "")

	return errors.WithStackIf(err)
}

// Reinstall reinstalls a server's software by utilizing the installation script
// for the server egg. This does not touch any existing files for the server,
// other than what the script modifies.
func (s *Server) Reinstall() error {
	if s.Environment.State() != environment.ProcessOfflineState {
		s.Log().Debug("waiting for server instance to enter a stopped state")
		if err := s.Environment.WaitForStop(s.Context(), time.Second*10, true); err != nil {
			return errors.WrapIf(err, "install: failed to stop running environment")
		}
	}

	s.Log().Info("syncing server state with remote source before executing re-installation process")
	if err := s.Sync(); err != nil {
		return errors.WrapIf(err, "install: failed to sync server state with Panel")
	}

	return s.install(true)
}

// Installer executes the installation script of a server. The default
// implementation uses the platform runner. Alternative
// implementations are registered on the server manager with WithInstaller.
//
// Run is invoked with the server's installation lock held (IsInstalling
// returns true) and must block until the script has finished. Returning an
// error marks the installation as failed towards the Panel.
type Installer interface {
	Run(s *Server, script *remote.InstallationScript) error
}

// platformInstaller runs an installation through the platform-specific InstallationProcess.
type platformInstaller struct{}

// Run runs the installation script and blocks until it
// has finished.
func (platformInstaller) Run(s *Server, script *remote.InstallationScript) error {
	p, err := NewInstallationProcess(s, script)
	if err != nil {
		return err
	}
	return p.Run()
}

// Internal installation function used to simplify reporting back to the Panel.
func (s *Server) internalInstall() error {
	script, err := s.client.GetInstallationScript(s.Context(), s.ID())
	if err != nil {
		return err
	}

	var installer Installer = platformInstaller{}
	if s.installer != nil {
		installer = s.installer
	}

	s.Log().Info("beginning installation process for server")
	if err := installer.Run(s, &script); err != nil {
		return err
	}

	s.Log().Info("completed installation process for server")
	return nil
}

// IsInstalling returns if the server is actively running the installation
// process by checking the status of the installer lock.
func (s *Server) IsInstalling() bool {
	return s.installing.Load()
}

func (s *Server) SetInstalling(state bool) {
	s.installing.Store(state)
	if state {
		s.Sftp().CancelAll()
	}
}

func (s *Server) IsTransferring() bool {
	return s.transferring.Load()
}

func (s *Server) SetTransferring(state bool) {
	s.transferring.Store(state)
	if state {
		s.Sftp().CancelAll()
	}
}

// startLifecycle atomically starts one of the mutually exclusive lifecycle
// operations (install, transfer, restore), returning false if any of them is
// already in progress. The check and the set are done under lifecycleMu so that
// two requests cannot both pass the check and start at once.
func (s *Server) startLifecycle(flag *system.AtomicBool) bool {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.installing.Load() || s.transferring.Load() || s.restoring.Load() {
		return false
	}
	flag.Store(true)
	s.Sftp().CancelAll()
	return true
}

// StartTransferring marks the server as being transferred, returning false if it
// already is, or if it is being installed or restored.
func (s *Server) StartTransferring() bool {
	return s.startLifecycle(s.transferring)
}

// StartRestoring marks the server as restoring a backup, returning false if it
// already is, or if it is being installed or transferred.
func (s *Server) StartRestoring() bool {
	return s.startLifecycle(s.restoring)
}

func (s *Server) IsRestoring() bool {
	return s.restoring.Load()
}

func (s *Server) SetRestoring(state bool) {
	s.restoring.Store(state)
	if state {
		s.Sftp().CancelAll()
	}
}

func (s *Server) IsInProtectedState() bool {
	return s.IsInstalling() || s.IsTransferring() || s.IsRestoring()
}

// SyncInstallState makes an HTTP request to the Panel instance notifying it that
// the server has completed the installation process, and what the state of the
// server is.
func (s *Server) SyncInstallState(successful, reinstall bool) error {
	return s.client.SetInstallationStatus(s.Context(), s.ID(), remote.InstallStatusRequest{
		Successful: successful,
		Reinstall:  reinstall,
	})
}

// redactedValue replaces the value of a sensitive variable in the installation log.
const redactedValue = "********"

// minSearchedSecretLength is the length a sensitive value needs before it is also searched
// for in the other variables: shorter values ("1", "true", "false") would hide unrelated text.
const minSearchedSecretLength = 6

// sensitiveKeyWords are matched anywhere in a variable name, sensitiveKeyParts only as a
// whole part of it (RCON_PASS, API_KEY, STEAM_ACC for the Steam game server token), so names
// like BYPASS_CHECK or MONKEY_MODE are kept.
var (
	sensitiveKeyWords = []string{"PASSWORD", "PASSWD", "TOKEN", "SECRET", "CREDENTIAL", "LICENSE", "PRIVATE", "APIKEY", "WEBHOOK", "RCONPASS"}
	sensitiveKeyParts = []string{"PASS", "PW", "PWD", "KEY", "AUTH", "ACC", "GSLT"}
)

// isSensitiveVariable reports whether the value of the environment variable with this
// name looks like a password, a token or a key.
func isSensitiveVariable(name string) bool {
	name = strings.ToUpper(name)
	for _, word := range sensitiveKeyWords {
		if strings.Contains(name, word) {
			return true
		}
	}
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '_' || r == '-' || r == '.' }) {
		for _, p := range sensitiveKeyParts {
			if part == p {
				return true
			}
		}
	}
	return false
}

// redactEnvironment hides the values of sensitive variables before they are written to the
// installation log. Those values are also hidden wherever they appear in another variable,
// such as STARTUP, which holds the start command with every variable already replaced.
func redactEnvironment(env []string) []string {
	var secrets []string
	out := make([]string, len(env))
	for i, e := range env {
		name, value, ok := strings.Cut(e, "=")
		if ok && value != "" && isSensitiveVariable(name) {
			if len(value) >= minSearchedSecretLength {
				secrets = append(secrets, value)
			}
			out[i] = name + "=" + redactedValue
			continue
		}
		out[i] = e
	}
	if len(secrets) == 0 {
		return out
	}

	// Replace the longest values first, so a secret that contains another one is fully hidden.
	sort.Slice(secrets, func(a, b int) bool { return len(secrets[a]) > len(secrets[b]) })
	pairs := make([]string, 0, len(secrets)*2)
	for _, secret := range secrets {
		pairs = append(pairs, secret, redactedValue)
	}
	replacer := strings.NewReplacer(pairs...)
	for i, e := range out {
		name, value, ok := strings.Cut(e, "=")
		if ok && value != redactedValue {
			out[i] = name + "=" + replacer.Replace(value)
		}
	}
	return out
}
