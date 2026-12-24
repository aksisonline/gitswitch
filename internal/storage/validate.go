package storage

import (
	"fmt"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
)

// IsReservedNickname reports whether a nickname collides with a command word
// (so `gitswitch <nickname>` could never reach the profile). The CLI sets it at
// startup from its command tree; nil means nothing is reserved.
var IsReservedNickname func(string) bool

// ValidateNickname rejects empty or whitespace-containing nicknames, leading
// dashes, and nicknames reserved by gitswitch commands.
func ValidateNickname(nickname string) error {
	if strings.TrimSpace(nickname) == "" || strings.ContainsAny(nickname, " \t\n") || strings.HasPrefix(nickname, "-") {
		return fmt.Errorf("invalid nickname %q — use a single word with no spaces, e.g. work", nickname)
	}
	if IsReservedNickname != nil && IsReservedNickname(nickname) {
		return fmt.Errorf("'%s' is a gitswitch command, so it can't be a nickname — pick another (e.g. %s-acct)", nickname, nickname)
	}
	return nil
}

// ValidateUserName rejects empty or whitespace-only git user names.
func ValidateUserName(userName string) error {
	if strings.TrimSpace(userName) == "" {
		return fmt.Errorf("name can't be empty")
	}
	return nil
}

// ValidateEmail verifies that email parses cleanly and includes a domain dot.
func ValidateEmail(email string) error {
	at := strings.Index(email, "@")
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email || at < 0 || !strings.Contains(email[at:], ".") {
		return fmt.Errorf("%q doesn't look like an email address", email)
	}
	return nil
}

// ValidateGHUser validates an optional GitHub username (empty is allowed).
func ValidateGHUser(ghUser string) error {
	trimmed := strings.TrimSpace(ghUser)
	if trimmed == "" {
		return nil
	}
	if strings.HasPrefix(trimmed, "-") {
		return fmt.Errorf("invalid GitHub username %q — use only letters, numbers, '.', '-', or '_' with no spaces", ghUser)
	}
	for _, r := range trimmed {
		isAlphaNum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !isAlphaNum && r != '.' && r != '_' && r != '-' {
			return fmt.Errorf("invalid GitHub username %q — use only letters, numbers, '.', '-', or '_' with no spaces", ghUser)
		}
	}
	return nil
}

// ValidateSSHKey verifies that a non-empty SSH key path points to an existing
// regular file (supporting ~/ expansion).
func ValidateSSHKey(sshKey string) error {
	if sshKey == "" {
		return nil
	}
	path := sshKey
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		return fmt.Errorf("SSH key file not found: %s", sshKey)
	}
	return nil
}

// ValidateProfile rejects input that would be accepted but misbehave later: a
// nickname that clashes with a command, an email that isn't one, an empty name,
// an SSH key file that doesn't exist, or an invalid GitHub username.
func ValidateProfile(nickname, userName, email, sshKey, ghUser string) error {
	if err := ValidateNickname(nickname); err != nil {
		return err
	}
	if err := ValidateUserName(userName); err != nil {
		return err
	}
	if err := ValidateEmail(email); err != nil {
		return err
	}
	if err := ValidateSSHKey(sshKey); err != nil {
		return err
	}
	return ValidateGHUser(ghUser)
}
