package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Account is one saved 2FA entry. It is stored in accounts.json.
type Account struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Secret string `json:"secret"`
}

// AccountView is what the frontend shows: an account plus its current code.
type AccountView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	SecondsLeft int    `json:"secondsLeft"`
	Error       string `json:"error"`
}

// AccountService is the Wails service the frontend calls.
// It loads the accounts, saves them, and makes codes.
type AccountService struct {
	mu       sync.Mutex
	loaded   bool
	dir      string
	file     string
	accounts []Account
}

// List returns all accounts with the code that is valid now.
func (s *AccountService) List() ([]AccountView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ensureLoaded(); err != nil {
		return nil, err
	}

	now := time.Now()
	views := make([]AccountView, 0, len(s.accounts))
	for _, a := range s.accounts {
		v := AccountView{
			ID:          a.ID,
			Name:        a.Name,
			SecondsLeft: SecondsLeft(now),
		}
		code, err := GenerateCode(a.Secret, now)
		if err != nil {
			v.Error = "Secret key is not valid Base32"
		} else {
			v.Code = code
		}
		views = append(views, v)
	}
	return views, nil
}

// Add checks the secret, saves a new account, and writes accounts.json.
func (s *AccountService) Add(name, secret string) error {
	clean := normalizeSecret(secret)
	if clean == "" {
		return errors.New("secret key is empty")
	}
	if _, err := GenerateCode(clean, time.Now()); err != nil {
		return errors.New("secret key is not valid Base32")
	}

	name = strings.TrimSpace(name)
	if name == "" {
		name = "Account"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ensureLoaded(); err != nil {
		return err
	}
	s.accounts = append(s.accounts, Account{ID: newID(), Name: name, Secret: clean})
	return s.save()
}

// Delete removes the account with the given ID and writes accounts.json.
func (s *AccountService) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ensureLoaded(); err != nil {
		return err
	}
	for i, a := range s.accounts {
		if a.ID == id {
			s.accounts = append(s.accounts[:i], s.accounts[i+1:]...)
			return s.save()
		}
	}
	return nil
}

// ensureLoaded reads accounts.json on the first call.
// Call it with s.mu locked.
func (s *AccountService) ensureLoaded() error {
	if s.loaded {
		return nil
	}

	dir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("could not find the user config folder: %w", err)
	}
	s.dir = filepath.Join(dir, "2fa-client-app")
	s.file = filepath.Join(s.dir, "accounts.json")

	data, err := os.ReadFile(s.file)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.accounts = []Account{}
			s.loaded = true
			return nil
		}
		return fmt.Errorf("could not read accounts.json: %w", err)
	}

	var accounts []Account
	if err := json.Unmarshal(data, &accounts); err != nil {
		return fmt.Errorf("accounts.json is damaged: %w", err)
	}
	s.accounts = accounts
	s.loaded = true
	return nil
}

// save writes the accounts to accounts.json. Call it with s.mu locked.
func (s *AccountService) save() error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("could not make the data folder: %w", err)
	}
	data, err := json.MarshalIndent(s.accounts, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.file, data, 0o600); err != nil {
		return fmt.Errorf("could not write accounts.json: %w", err)
	}
	return nil
}

// newID makes a random ID for a new account.
func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
