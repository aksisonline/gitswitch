package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateProfile(t *testing.T) {
	IsReservedNickname = func(n string) bool { return n == "shell" || n == "list" }
	defer func() { IsReservedNickname = nil }()
	cases := []struct {
		nick, name, email, key, ghUser string
		ok                             bool
	}{
		{"work", "Ada", "ada@corp.example", "", "", true},
		{"work", "Ada", "ada@corp.example", "", "octocat", true},
		{"work", "Ada", "ada@corp.example", "", "alice-corp", true},
		{"work", "Ada", "ada@corp.example", "", "alice.smith", true},
		{"work", "Ada", "ada@corp.example", "", "Microsoft Windows", false},
		{"work", "Ada", "ada@corp.example", "", "--flag", false},
		{"work", "Ada", "ada@corp.example", "", "bad/user", false},
		{"work", "Ada", "not-an-email", "", "", false},
		{"work", "", "ada@corp.example", "", "", false},
		{"work", "  ", "ada@corp.example", "", "", false},
		{"shell", "Ada", "ada@corp.example", "", "", false},
		{"list", "Ada", "ada@corp.example", "", "", false},
		{"my work", "Ada", "ada@corp.example", "", "", false},
		{"", "Ada", "ada@corp.example", "", "", false},
		{"work", "Ada", "ada@corp.example", "/no/such/key", "", false},
	}
	for _, c := range cases {
		err := ValidateProfile(c.nick, c.name, c.email, c.key, c.ghUser)
		if (err == nil) != c.ok {
			t.Errorf("%+v: err=%v, want ok=%v", c, err, c.ok)
		}
	}
}

func TestValidateGHUser(t *testing.T) {
	cases := []struct {
		ghUser string
		ok     bool
	}{
		{"", true},
		{"   ", true},
		{"octocat", true},
		{"alice-corp", true},
		{"alice.smith", true},
		{"alice_123", true},
		{"Microsoft Windows", false},
		{"--flag", false},
		{"bad/user", false},
	}
	for _, c := range cases {
		err := ValidateGHUser(c.ghUser)
		if (err == nil) != c.ok {
			t.Errorf("ValidateGHUser(%q): err=%v, want ok=%v", c.ghUser, err, c.ok)
		}
	}
}

func TestFieldValidators(t *testing.T) {
	IsReservedNickname = func(n string) bool { return n == "shell" }
	defer func() { IsReservedNickname = nil }()

	if err := ValidateNickname("work"); err != nil {
		t.Errorf("ValidateNickname(work): %v", err)
	}
	if err := ValidateNickname("-bad"); err == nil {
		t.Errorf("ValidateNickname(-bad): expected error")
	}
	if err := ValidateNickname("shell"); err == nil {
		t.Errorf("ValidateNickname(shell): expected error")
	}

	if err := ValidateUserName("Ada"); err != nil {
		t.Errorf("ValidateUserName(Ada): %v", err)
	}
	if err := ValidateUserName("   "); err == nil {
		t.Errorf("ValidateUserName(blank): expected error")
	}

	if err := ValidateEmail("ada@corp.example"); err != nil {
		t.Errorf("ValidateEmail(valid): %v", err)
	}
	if err := ValidateEmail("invalid"); err == nil {
		t.Errorf("ValidateEmail(invalid): expected error")
	}

	if err := ValidateSSHKey(""); err != nil {
		t.Errorf("ValidateSSHKey(empty): %v", err)
	}
	tmpDir := t.TempDir()
	keyPath := filepath.Join(tmpDir, "id_ed25519")
	if err := os.WriteFile(keyPath, []byte("key"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSSHKey(keyPath); err != nil {
		t.Errorf("ValidateSSHKey(valid file): %v", err)
	}
	if err := ValidateSSHKey(tmpDir); err == nil {
		t.Errorf("ValidateSSHKey(dir): expected error")
	}
}
