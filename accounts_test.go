package main

import (
	"testing"
)

func TestAccountServiceAddListDelete(t *testing.T) {
	if testing.Short() {
		t.Skip("uses a temp config folder")
	}
	// Point the user config folder at a temp folder so the real accounts.json
	// is not touched.
	t.Setenv("AppData", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	s := &AccountService{}

	if err := s.Add("GitHub", "gezd gnbv gy3t qojq gezd gnbv gy3t qojq"); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := s.Add("", "not base32!"); err == nil {
		t.Error("Add with a bad secret: want an error, got nil")
	}

	list, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("List: got %d accounts, want 1", len(list))
	}
	if list[0].Name != "GitHub" {
		t.Errorf("name = %q, want GitHub", list[0].Name)
	}
	if len(list[0].Code) != 6 || list[0].Error != "" {
		t.Errorf("code = %q, error = %q, want a 6-digit code and no error", list[0].Code, list[0].Error)
	}
	if list[0].SecondsLeft < 1 || list[0].SecondsLeft > Period {
		t.Errorf("secondsLeft = %d, want 1..%d", list[0].SecondsLeft, Period)
	}

	// A new service must read the same data back from the JSON file.
	s2 := &AccountService{}
	list2, err := s2.List()
	if err != nil {
		t.Fatalf("List after reload: %v", err)
	}
	if len(list2) != 1 || list2[0].ID != list[0].ID {
		t.Fatalf("reload: got %+v, want the saved account", list2)
	}

	if err := s2.Delete(list2[0].ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list3, err := s2.List()
	if err != nil {
		t.Fatalf("List after delete: %v", err)
	}
	if len(list3) != 0 {
		t.Errorf("after delete: got %d accounts, want 0", len(list3))
	}
}
