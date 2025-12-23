//go:build windows

package storage

// NewPlatformStore creates the appropriate store for the current platform
func NewPlatformStore() (CredentialStore, error) {
	return NewWindowsStore(), nil
}