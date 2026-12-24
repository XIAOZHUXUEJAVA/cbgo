package app

import "fmt"

// AutostartLaunchArg is appended to the registry command so launches at user
// sign-in start minimized to the tray instead of showing the main window.
const AutostartLaunchArg = "--autostart"

// AutostartService toggles launching cbgo when the user signs in to Windows.
// The registry entry is the single source of truth; nothing is persisted in
// app_settings.
type AutostartService struct{}

func NewAutostartService() *AutostartService {
	return &AutostartService{}
}

// IsAutostartEnabled reports whether the current executable is registered to
// start at sign-in and has not been disabled from Task Manager.
func (s *AutostartService) IsAutostartEnabled() bool {
	if s == nil {
		return false
	}
	return autostartEnabled()
}

// SetAutostartEnabled registers or removes the current executable from the
// per-user startup entries.
func (s *AutostartService) SetAutostartEnabled(enabled bool) error {
	if s == nil {
		return fmt.Errorf("autostart service is not initialized")
	}
	return setAutostartEnabled(enabled)
}
