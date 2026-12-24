package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreHasConfig(t *testing.T) {
	t.Run("false on fresh dir", func(t *testing.T) {
		s := NewAt(t.TempDir())
		if s.HasConfig() {
			t.Fatalf("expected HasConfig() == false on fresh directory")
		}
	})

	t.Run("true after Save empty slice", func(t *testing.T) {
		s := NewAt(t.TempDir())
		if err := s.Save([]Profile{}); err != nil {
			t.Fatalf("Save([]Profile{}): %v", err)
		}
		if !s.HasConfig() {
			t.Fatalf("expected HasConfig() == true after Save([]Profile{})")
		}
	})

	t.Run("true after Add then Remove leaving empty profiles", func(t *testing.T) {
		s := NewAt(t.TempDir())
		if err := s.Add("work", "Ada Lovelace", "ada@corp.example", "", "", "ada"); err != nil {
			t.Fatalf("Add: %v", err)
		}
		if err := s.Remove("work"); err != nil {
			t.Fatalf("Remove: %v", err)
		}
		profiles, err := s.Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if len(profiles) != 0 {
			t.Fatalf("expected 0 profiles after Remove, got %d", len(profiles))
		}
		if !s.HasConfig() {
			t.Fatalf("expected HasConfig() == true after deleting all profiles")
		}
	})

	t.Run("true when only legacy profiles.json exists", func(t *testing.T) {
		dir := t.TempDir()
		s := NewAt(dir)
		if err := os.WriteFile(filepath.Join(dir, "profiles.json"), []byte("[]"), 0600); err != nil {
			t.Fatalf("WriteFile profiles.json: %v", err)
		}
		if !s.HasConfig() {
			t.Fatalf("expected HasConfig() == true when legacy profiles.json exists")
		}
	})
}
