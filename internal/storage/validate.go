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

// ValidateProfile rejects input that would be accepted but misbehave later: a
// nickname that clashes with a command, an email that isn't one, an empty name,
// or an SSH key file that doesn't exist.
func ValidateProfile(nickname, userName, email, sshKey string) error {
	if strings.TrimSpace(nickname) == "" || strings.ContainsAny(nickname, " \t\n") || strings.HasPrefix(nickname, "-") {
		return fmt.Errorf("invalid nickname %q — use a single word with no spaces, e.g. work", nickname)
	}
	if IsReservedNickname != nil && IsReservedNickname(nickname) {
		return fmt.Errorf("'%s' is a gitswitch command, so it can't be a nickname — pick another (e.g. %s-acct)", nickname, nickname)
	}
	if strings.TrimSpace(userName) == "" {
		return fmt.Errorf("name can't be empty")
	}
	if a, err := mail.ParseAddress(email); err != nil || a.Address != email || !strings.Contains(email[strings.Index(email, "@"):], ".") {
		return fmt.Errorf("%q doesn't look like an email address", email)
	}
	if sshKey != "" {
		path := sshKey
		if strings.HasPrefix(path, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				path = filepath.Join(home, path[2:])
			}
		}
		if st, err := os.Stat(path); err != nil || st.IsDir() {
			return fmt.Errorf("SSH key file not found: %s", sshKey)
		}
	}
	return nil
}
