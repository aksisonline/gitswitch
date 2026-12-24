package main

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/aksisonline/gitswitch/internal/credential"
	"github.com/aksisonline/gitswitch/internal/git"
	"github.com/aksisonline/gitswitch/internal/history"
	"github.com/aksisonline/gitswitch/internal/storage"
)

func TestActiveAccountForHost(t *testing.T) {
	accounts := []git.GHAccount{
		{Login: "alice", Host: "github.com", Active: false},
		{Login: "alice", Host: "ghe.acme.com", Active: true},
		{Login: "bob", Host: "github.com", Active: true},
	}
	got, ok := activeAccountForHost(accounts, "github.com")
	if !ok || got.Login != "bob" {
		t.Fatalf("got %+v, ok=%v; want bob/true", got, ok)
	}
	if _, ok := activeAccountForHost(accounts, "gitlab.example.com"); ok {
		t.Fatal("expected no match for unrelated host")
	}
}

// TestPickLoggedInAccount covers the multi-account-on-one-host case that
// the old activeAccountForHost logic got wrong: when a host already has an
// active account and you log in a *different* one, gh makes the new one
// active and the old one inactive — pickLoggedInAccount must return the
// newly-activated account, not the previously-active one.
func TestPickLoggedInAccount(t *testing.T) {
	// Before: abhiramkanna active, aksisonline present but inactive.
	before := []git.GHAccount{
		{Login: "abhiramkanna-edirq", Host: "github.com", Active: true},
		{Login: "aksisonline", Host: "github.com", Active: false},
	}
	// After logging in as aksisonline: it became active, abhiramkanna didn't.
	after := []git.GHAccount{
		{Login: "abhiramkanna-edirq", Host: "github.com", Active: false},
		{Login: "aksisonline", Host: "github.com", Active: true},
	}

	got, ok := pickLoggedInAccount(before, after, "github.com")
	if !ok || got.Login != "aksisonline" {
		t.Fatalf("got %+v, ok=%v; want aksisonline/true", got, ok)
	}

	// Re-auth of the already-active account: active login unchanged.
	same := []git.GHAccount{
		{Login: "abhiramkanna-edirq", Host: "github.com", Active: true},
		{Login: "aksisonline", Host: "github.com", Active: false},
	}
	if got, ok := pickLoggedInAccount(same, same, "github.com"); !ok || got.Login != "abhiramkanna-edirq" {
		t.Fatalf("re-auth: got %+v, ok=%v; want abhiramkanna-edirq/true", got, ok)
	}

	// Fresh host: only the new account exists/active afterwards.
	freshBefore := []git.GHAccount{{Login: "bob", Host: "github.com", Active: true}}
	freshAfter := []git.GHAccount{
		{Login: "bob", Host: "github.com", Active: true},
		{Login: "carol", Host: "ghe.acme.com", Active: true},
	}
	if got, ok := pickLoggedInAccount(freshBefore, freshAfter, "ghe.acme.com"); !ok || got.Login != "carol" {
		t.Fatalf("fresh host: got %+v, ok=%v; want carol/true", got, ok)
	}

	if _, ok := pickLoggedInAccount(before, after, "gitlab.example.com"); ok {
		t.Fatal("expected no match for unrelated host")
	}
}

// TestPickLoggedInAccount_Live switches the real active github.com account
// on this machine and verifies detection without misattributing, then
// restores the original active account. Skips if fewer than two
// github.com accounts are logged in.
func TestPickLoggedInAccount_Live(t *testing.T) {
	if !git.IsGHInstalled() {
		t.Skip("gh not installed")
	}
	all := git.ListGHUsers()
	var ghc []git.GHAccount
	for _, a := range all {
		if a.Host == "github.com" {
			ghc = append(ghc, a)
		}
	}
	if len(ghc) < 2 {
		t.Skip("need >=2 github.com accounts to exercise multi-account detection")
	}

	var active, other string
	for _, a := range ghc {
		if a.Active {
			active = a.Login
		} else {
			other = a.Login
		}
	}
	if active == "" || other == "" {
		t.Skip("no inactive github.com account to switch to")
	}

	// Make `other` active — simulating what `gh auth login` does for it.
	runGH := func(args ...string) error {
		cmd := exec.Command("gh", args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("gh %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return err
	}
	if err := runGH("auth", "switch", "--user", other); err != nil {
		t.Fatalf("could not switch active account to %s: %v", other, err)
	}
	// Always restore the original active account.
	defer runGH("auth", "switch", "--user", active)

	before := []git.GHAccount{{Login: active, Host: "github.com", Active: true}}
	after := git.ListGHUsers()

	got, ok := pickLoggedInAccount(before, after, "github.com")
	if !ok || got.Login != other {
		t.Fatalf("live: got %+v, ok=%v; want %s/true", got, ok, other)
	}
}

func TestCommandAllowsMissingGit(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"bare invocation", []string{"gitswitch"}, true},
		{"doctor", []string{"gitswitch", "doctor"}, true},
		{"snake", []string{"gitswitch", "snake"}, true},
		{"add", []string{"gitswitch", "add"}, false},
	}
	for _, c := range cases {
		if got := commandAllowsMissingGit(c.args); got != c.want {
			t.Errorf("%s: commandAllowsMissingGit(%v) = %v, want %v", c.name, c.args, got, c.want)
		}
	}
}

// TestSwitchOverridesPinInCurrentRepo verifies issue #43: running
// `gitswitch switch <other>` inside a pinned repo updates both global and local
// .git/config so git commits, `gitswitch ghuser`, and HTTPS pushes immediately
// use `<other>`, while preserving the remembered pin in history.json so the
// next `cd` (`gitswitch recommend`) nudges back to the pinned profile.
func TestSwitchOverridesPinInCurrentRepo(t *testing.T) {
	st, repo := setupGuardTestEnv(t)
	origStore := store
	store = st
	t.Cleanup(func() { store = origStore })

	if err := st.Add("tunnckoCore", "Charlike", "charlike@example.com", "", "", "tunnckoCore"); err != nil {
		t.Fatal(err)
	}
	if err := st.Add("olstenlarck", "Olsten", "olsten@example.com", "", "", "olstenlarck"); err != nil {
		t.Fatal(err)
	}

	t.Chdir(repo)
	repoKey := history.GetRepoKeyForPath(repo)

	// Pin repo to tunnckoCore (local git config + history.json).
	pPinned, err := st.Get("tunnckoCore")
	if err != nil {
		t.Fatal(err)
	}
	if err := applyGitConfig(git.New(false), pPinned); err != nil {
		t.Fatal(err)
	}
	if err := history.Pin(repoKey, "tunnckoCore"); err != nil {
		t.Fatal(err)
	}

	// Explicitly switch to olstenlarck while inside the pinned repo.
	if err := quickSwitch("olstenlarck"); err != nil {
		t.Fatalf("quickSwitch(olstenlarck): %v", err)
	}

	// 1. Local .git/config must now use olstenlarck's email so git commits use it.
	if got := git.LocalEmail(repo); got != "olsten@example.com" {
		t.Errorf("local email after switch = %q, want olsten@example.com", got)
	}

	// 2. `gitswitch ghuser` / credential helper must resolve olstenlarck, not tunnckoCore.
	if got := credential.ResolveGHUser(st, repoKey, repo); got != "olstenlarck" {
		t.Errorf("ResolveGHUser after switch = %q, want olstenlarck", got)
	}

	// 3. Remembered pin in history.json must still be tunnckoCore.
	if got := history.GetPinned(repoKey); got != "tunnckoCore" {
		t.Errorf("history.GetPinned = %q, want tunnckoCore", got)
	}

	// 4. `recommend` must now nudge back to tunnckoCore on the next cd.
	if err := recommendCmd.RunE(recommendCmd, nil); err != nil {
		t.Errorf("expected recommendCmd to recommend pinned profile tunnckoCore after override, got err: %v", err)
	}

	// 5. Switching back to tunnckoCore silences `recommend` again.
	if err := quickSwitch("tunnckoCore"); err != nil {
		t.Fatalf("quickSwitch(tunnckoCore): %v", err)
	}
	if err := recommendCmd.RunE(recommendCmd, nil); err == nil {
		t.Errorf("expected recommendCmd to return errNoRecommendation when matching pin")
	}
}

func TestRemoveActiveAndLastProfile(t *testing.T) {
	st, _ := setupGuardTestEnv(t)
	origStore := store
	store = st
	t.Cleanup(func() { store = origStore })

	if err := st.Add("work", "Alice", "alice@work.com", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "config", "--global", "user.name", "Alice").Run(); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "config", "--global", "user.email", "alice@work.com").Run(); err != nil {
		t.Fatal(err)
	}

	if removeCmd.Flags().Lookup("yes") == nil {
		removeCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt when removing your only profile")
	}
	if err := removeCmd.Flags().Set("yes", "true"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = removeCmd.Flags().Set("yes", "false") })

	if err := removeCmd.RunE(removeCmd, []string{"work"}); err != nil {
		t.Fatalf("removeCmd.RunE: %v", err)
	}

	name, email, err := git.New(true).GetUser()
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if name != "" || email != "" {
		t.Errorf("expected global git user to be cleared, got %q <%s>", name, email)
	}

	out, err := exec.Command("git", "config", "--global", "--bool", "user.useConfigOnly").Output()
	if err != nil || strings.TrimSpace(string(out)) != "true" {
		t.Errorf("expected global user.useConfigOnly=true, got %q (err=%v)", strings.TrimSpace(string(out)), err)
	}

	prefs, err := st.LoadPrefs()
	if err != nil {
		t.Fatalf("LoadPrefs: %v", err)
	}
	if !prefs.UseConfigOnlyManaged {
		t.Errorf("expected prefs.UseConfigOnlyManaged == true")
	}
	if !st.HasConfig() {
		t.Errorf("expected st.HasConfig() == true")
	}
	profiles, err := st.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(profiles) != 0 {
		t.Errorf("expected 0 profiles, got %d", len(profiles))
	}
}

func TestUninstallUseConfigOnly(t *testing.T) {
	if uninstallCmd.Flags().Lookup("shell") == nil {
		uninstallCmd.Flags().String("shell", "", "Shell to clean up: zsh, bash or fish (default: auto-detect)")
	}

	t.Run("managed useConfigOnly is unset", func(t *testing.T) {
		st, _ := setupGuardTestEnv(t)
		origStore := store
		store = st
		t.Cleanup(func() { store = origStore })
		t.Setenv("SHELL", "/bin/bash")

		if err := exec.Command("git", "config", "--global", "user.useConfigOnly", "true").Run(); err != nil {
			t.Fatal(err)
		}
		if err := st.SavePrefs(storage.Prefs{UseConfigOnlyManaged: true}); err != nil {
			t.Fatal(err)
		}

		if err := uninstallCmd.Flags().Set("shell", "bash"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = uninstallCmd.Flags().Set("shell", "") })

		if err := uninstallCmd.RunE(uninstallCmd, nil); err != nil {
			t.Fatalf("uninstallCmd.RunE: %v", err)
		}

		if out, err := exec.Command("git", "config", "--global", "--bool", "user.useConfigOnly").Output(); err == nil {
			t.Errorf("expected user.useConfigOnly to be unset, got %q", strings.TrimSpace(string(out)))
		}
		prefs, err := st.LoadPrefs()
		if err != nil {
			t.Fatalf("LoadPrefs: %v", err)
		}
		if prefs.UseConfigOnlyManaged {
			t.Errorf("expected prefs.UseConfigOnlyManaged == false")
		}
	})

	t.Run("user-configured useConfigOnly is preserved", func(t *testing.T) {
		st, _ := setupGuardTestEnv(t)
		origStore := store
		store = st
		t.Cleanup(func() { store = origStore })
		t.Setenv("SHELL", "/bin/bash")

		if err := exec.Command("git", "config", "--global", "user.useConfigOnly", "true").Run(); err != nil {
			t.Fatal(err)
		}
		if err := st.SavePrefs(storage.Prefs{UseConfigOnlyManaged: false}); err != nil {
			t.Fatal(err)
		}

		if err := uninstallCmd.Flags().Set("shell", "bash"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = uninstallCmd.Flags().Set("shell", "") })

		if err := uninstallCmd.RunE(uninstallCmd, nil); err != nil {
			t.Fatalf("uninstallCmd.RunE: %v", err)
		}

		out, err := exec.Command("git", "config", "--global", "--bool", "user.useConfigOnly").Output()
		if err != nil || strings.TrimSpace(string(out)) != "true" {
			t.Errorf("expected user.useConfigOnly to remain true, got %q (err=%v)", strings.TrimSpace(string(out)), err)
		}
	})
}
