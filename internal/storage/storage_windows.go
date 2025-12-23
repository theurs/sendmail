//go:build windows

package storage

import (
	"fmt"

	"github.com/danieljoos/wincred"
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

// WindowsStore реализация хранилища для Windows
type WindowsStore struct{}

func NewWindowsStore() *WindowsStore {
	return &WindowsStore{}
}

func (w *WindowsStore) SaveToken(token string) error {
	cred := wincred.NewGenericCredential("SendMailApp")
	cred.CredentialBlob = []byte(token)
	cred.Attributes = nil
	cred.TargetAlias = ""
	cred.Comment = "SendMail token"
	cred.Persist = wincred.PersistLocalMachine
	return cred.Write()
}

func (w *WindowsStore) GetToken() (string, error) {
	cred, err := wincred.GetGenericCredential("SendMailApp")
	if err != nil {
		return "", err
	}
	return string(cred.CredentialBlob), nil
}

func (w *WindowsStore) DeleteToken() error {
	cred, err := wincred.GetGenericCredential("SendMailApp")
	if err != nil {
		return err
	}
	return cred.Delete()
}

func (w *WindowsStore) DeleteTarget() error {
	cred, err := wincred.GetGenericCredential("SendMailTarget")
	if err != nil {
		return err
	}
	return cred.Delete()
}

func (w *WindowsStore) DeleteAll() error {
	// Delete token credential
	tokenCred, err := wincred.GetGenericCredential("SendMailApp")
	if err == nil {
		_ = tokenCred.Delete() // Ignore error if credential doesn't exist
	}

	// Delete target credential
	targetCred, err := wincred.GetGenericCredential("SendMailTarget")
	if err == nil {
		_ = targetCred.Delete() // Ignore error if credential doesn't exist
	}

	return nil
}

func (w *WindowsStore) SaveTarget(target string) error {
	cred := wincred.NewGenericCredential("SendMailTarget")
	cred.CredentialBlob = []byte(target)
	cred.Attributes = nil
	cred.TargetAlias = ""
	cred.Comment = "SendMail target (ChatID)"
	cred.Persist = wincred.PersistLocalMachine
	return cred.Write()
}

func (w *WindowsStore) GetTarget() (string, error) {
	cred, err := wincred.GetGenericCredential("SendMailTarget")
	if err != nil {
		return "", err
	}
	return string(cred.CredentialBlob), nil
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