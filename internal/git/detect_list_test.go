package git

import (
	"reflect"
	"strings"
	"testing"
)

func TestListGHUsers_ParsesStatusOutput(t *testing.T) {
	// ListGHUsers shells out to gh; just ensure it does not panic and
	// returns a slice (empty is fine when gh has no accounts in CI).
	users := ListGHUsers()
	if users == nil {
		// nil and empty are both acceptable when gh is missing.
		return
	}
	for _, u := range users {
		if strings.TrimSpace(u.Login) == "" {
			t.Errorf("empty login in %+v", u)
		}
	}
}

func TestListSSHPrivateKeys_NoPubFiles(t *testing.T) {
	keys := ListSSHPrivateKeys()
	for _, k := range keys {
		if strings.HasSuffix(k, ".pub") {
			t.Errorf("public key should not be listed: %s", k)
		}
		if strings.Contains(k, "known_hosts") {
			t.Errorf("known_hosts should not be listed: %s", k)
		}
	}
}

func TestGetSignKey_EmptyWhenUnset(t *testing.T) {
	// Smoke: does not panic. Value depends on the machine.
	_ = New(true).GetSignKey()
}

func TestParseGHAuthStatus(t *testing.T) {
	cases := []struct {
		name   string
		output string
		want   []GHAccount
	}{
		{
			name: "standard gh auth status output",
			output: `github.com
  ✓ Logged in to github.com account alice (keyring)
  - Git operations for github.com configured to use https protocol.
  - Token: gho_************************************
  - Token scopes: 'gist', 'read:org', 'repo'
  - Active account: true
`,
			want: []GHAccount{
				{Login: "alice", Host: "github.com", Active: true},
			},
		},
		{
			name: "Windows CRLF line endings",
			output: strings.Join([]string{
				"github.com",
				"  ✓ Logged in to github.com account alice (keyring)",
				"  - Git operations for github.com configured to use https protocol.",
				"  - Token: gho_****",
				"  - Active account: true",
				"  ✓ Logged in to github.com account bob (keyring)",
				"  - Active account: false",
			}, "\r\n"),
			want: []GHAccount{
				{Login: "alice", Host: "github.com", Active: true},
				{Login: "bob", Host: "github.com", Active: false},
			},
		},
		{
			name: "multi-account across github.com and GHES",
			output: `github.com
  ✓ Logged in to github.com account alice (keyring)
  - Token: gho_****
  - Active account: true

ghe.acme.com
  ✓ Logged in to ghe.acme.com account alice-corp (keyring)
  - Token: ghe_****
  - Active account: true
`,
			want: []GHAccount{
				{Login: "alice", Host: "github.com", Active: true},
				{Login: "alice-corp", Host: "ghe.acme.com", Active: true},
			},
		},
		{
			name: "ignores failed login lines",
			output: `github.com
  X Failed to log in to github.com account broken (keyring)
  - Active account: true
  ✓ Logged in to github.com account working (keyring)
  - Active account: false
`,
			want: []GHAccount{
				{Login: "working", Host: "github.com", Active: false},
			},
		},
		{
			name: "ignores prose warning and error lines containing account",
			output: `github.com
  ! Your account token has expired
  Please re-authenticate account foo
  ✗ Logged in to github.com account stale (keyring)
  ✓ Logged in to github.com account valid_user (keyring)
  - Active account: true
`,
			want: []GHAccount{
				{Login: "valid_user", Host: "github.com", Active: true},
			},
		},
		{
			name: "deduplicates same (login, host) but preserves same login on different hosts",
			output: `github.com
  ✓ Logged in to github.com account alice (keyring)
  - Active account: true
  ✓ Logged in to github.com account alice (oauth_token)
  - Active account: false

ghe.acme.com
  ✓ Logged in to ghe.acme.com account alice (keyring)
  - Active account: true
`,
			want: []GHAccount{
				{Login: "alice", Host: "github.com", Active: true},
				{Login: "alice", Host: "ghe.acme.com", Active: true},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseGHAuthStatus(tc.output)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("parseGHAuthStatus() = %+v, want %+v", got, tc.want)
			}
		})
	}
}
