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
			v.Error = err.Error()
		} else {
			v.Code = code
		}
		views = append(views, v)
	}
	return views, nil
}

const (
	maxNameRunes   = 100
	maxSecretChars = 512
)

// Add checks the secret, saves a new account, and writes accounts.json.
func (s *AccountService) Add(name, secret string) error {
	clean := normalizeSecret(secret)
	if clean == "" {
		return errors.New("secret key is empty")
	}
	if len(clean) > maxSecretChars {
		return errors.New("secret key is too long")
	}
	if _, err := GenerateCode(clean, time.Now()); err != nil {
		return err
	}

	name = strings.TrimSpace(name)
	if len([]rune(name)) > maxNameRunes {
		return errors.New("account name is too long")
	}
	if name == "" {
		name = "Account"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.ensureLoaded(); err != nil {
		return err
	}
	for _, a := range s.accounts {
		if normalizeSecret(a.Secret) == clean {
			return errors.New("that secret key is already added")
		}
	}
	s.accounts = append(s.accounts, Account{ID: newID(), Name: name, Secret: clean})
	if err := s.save(); err != nil {
		// Roll back so memory matches the file on disk.
		s.accounts = s.accounts[:len(s.accounts)-1]
		return err
	}
	return nil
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
			if err := s.save(); err != nil {
				// Roll back so memory matches the file on disk.
				s.accounts = append(s.accounts, Account{})
				copy(s.accounts[i+1:], s.accounts[i:])
				s.accounts[i] = a
				return err
			}
			return nil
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

	if len(strings.TrimSpace(string(data))) == 0 {
		s.accounts = []Account{}
		s.loaded = true
		return nil
	}

	var accounts []Account
	if err := json.Unmarshal(data, &accounts); err != nil {
		return fmt.Errorf("accounts.json is damaged: %w", err)
	}
	if accounts == nil {
		accounts = []Account{}
	}
	// Repair entries with a missing or duplicate ID (e.g. after a hand
	// edit) so every account stays individually addressable, and store
	// secrets in normalized form.
	seen := make(map[string]bool, len(accounts))
	for i := range accounts {
		accounts[i].Secret = normalizeSecret(accounts[i].Secret)
		if accounts[i].ID == "" || seen[accounts[i].ID] {
			accounts[i].ID = newID()
		}
		seen[accounts[i].ID] = true
	}
	s.accounts = accounts
	s.loaded = true
	return nil
}

// save writes the accounts to accounts.json. Call it with s.mu locked.
// The write is atomic: the data goes to a temp file in the same folder
// and is then renamed over accounts.json, so a crash mid-write cannot
// leave a truncated file behind.
func (s *AccountService) save() error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("could not make the data folder: %w", err)
	}
	accounts := s.accounts
	if accounts == nil {
		accounts = []Account{}
	}
	data, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(s.dir, "accounts.json.tmp-*")
	if err != nil {
		return fmt.Errorf("could not write accounts.json: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // No-op once the rename below succeeds.

	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("could not write accounts.json: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("could not write accounts.json: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("could not write accounts.json: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("could not write accounts.json: %w", err)
	}
	if err := os.Rename(tmpName, s.file); err != nil {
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
