//go:build !windows

package storage

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
)

// CredentialStore интерфейс для хранилища учетных данных
type CredentialStore interface {
	SaveToken(token string) error
	GetToken() (string, error)
	DeleteToken() error
	DeleteAll() error
	SaveTarget(target string) error
	GetTarget() (string, error)
	DeleteTarget() error
}

// FileStore реализация хранилища для Linux/macOS
type FileStore struct {
	configDir string
}

func NewFileStore() (*FileStore, error) {
	usr, err := user.Current()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(usr.HomeDir, ".config", "sendmail")
	err = os.MkdirAll(configDir, 0700)
	if err != nil {
		return nil, err
	}

	return &FileStore{configDir: configDir}, nil
}

func (f *FileStore) SaveToken(token string) error {
	tokenPath := filepath.Join(f.configDir, "token")
	return os.WriteFile(tokenPath, []byte(token), 0600)
}

func (f *FileStore) GetToken() (string, error) {
	tokenPath := filepath.Join(f.configDir, "token")
	token, err := os.ReadFile(tokenPath)
	if err != nil {
		return "", err
	}
	return string(token), nil
}

func (f *FileStore) DeleteToken() error {
	tokenPath := filepath.Join(f.configDir, "token")
	return os.Remove(tokenPath)
}

func (f *FileStore) DeleteTarget() error {
	targetPath := filepath.Join(f.configDir, "target")
	return os.Remove(targetPath)
}

func (f *FileStore) DeleteAll() error {
	tokenPath := filepath.Join(f.configDir, "token")
	targetPath := filepath.Join(f.configDir, "target")

	// Delete token file (ignore error if file doesn't exist)
	_ = os.Remove(tokenPath)

	// Delete target file (ignore error if file doesn't exist)
	_ = os.Remove(targetPath)

	return nil
}

func (f *FileStore) SaveTarget(target string) error {
	targetPath := filepath.Join(f.configDir, "target")
	return os.WriteFile(targetPath, []byte(target), 0600)
}

func (f *FileStore) GetTarget() (string, error) {
	targetPath := filepath.Join(f.configDir, "target")
	target, err := os.ReadFile(targetPath)
	if err != nil {
		return "", err
	}
	return string(target), nil
}

// MemoryStore реализация хранилища в памяти для тестов
type MemoryStore struct {
	tokens map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tokens: make(map[string]string),
	}
}

func (m *MemoryStore) SaveToken(token string) error {
	m.tokens["token"] = token
	return nil
}

func (m *MemoryStore) GetToken() (string, error) {
	token, exists := m.tokens["token"]
	if !exists {
		return "", fmt.Errorf("token not found")
	}
	return token, nil
}

func (m *MemoryStore) DeleteToken() error {
	delete(m.tokens, "token")
	return nil
}

func (m *MemoryStore) DeleteTarget() error {
	delete(m.tokens, "target")
	return nil
}

func (m *MemoryStore) DeleteAll() error {
	delete(m.tokens, "token")
	delete(m.tokens, "target")
	return nil
}

func (m *MemoryStore) SaveTarget(target string) error {
	m.tokens["target"] = target
	return nil
}

func (m *MemoryStore) GetTarget() (string, error) {
	target, exists := m.tokens["target"]
	if !exists {
		return "", fmt.Errorf("target not found")
	}
	return target, nil
}