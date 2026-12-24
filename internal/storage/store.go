package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Profile struct {
	Nickname string `json:"nickname"  yaml:"nickname"`
	UserName string `json:"user_name"  yaml:"user_name"`
	Email    string `json:"email"      yaml:"email"`
	SignKey  string `json:"sign_key,omitempty"  yaml:"sign_key,omitempty"`
	SSHKey   string `json:"ssh_key,omitempty"   yaml:"ssh_key,omitempty"`
	GHUser   string `json:"gh_user,omitempty"   yaml:"gh_user,omitempty"`
	Active   bool   `json:"active"     yaml:"active"`
}

// legacyProfile handles migration from older JSON formats.
type legacyProfile struct {
	Nickname string `json:"nickname"`
	UserName string `json:"user_name"`
	Name     string `json:"name"` // v1: was both label and git user.name
	Email    string `json:"email"`
	SignKey  string `json:"sign_key,omitempty"`
	SSHKey   string `json:"ssh_key,omitempty"`
	GHUser   string `json:"gh_user,omitempty"`
	Active   bool   `json:"active"`
}

// configFile is the on-disk YAML schema (v2+).
type configFile struct {
	Version  int       `yaml:"version"`
	Profiles []Profile `yaml:"profiles"`
}

type Store struct {
	path        string
	wasMigrated bool
	bakCreated  bool
}

// WasMigrated reports whether Load() performed a first-run migration from
// profiles.json to config.yaml during this session.
func (s *Store) WasMigrated() bool { return s.wasMigrated }

// BakCreated reports whether the .v1.bak backup file was successfully created
// during migration. False means profiles.json may still be present.
func (s *Store) BakCreated() bool { return s.bakCreated }

func New() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".config", "gitswitch")
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, err
	}
	return &Store{path: path}, nil
}

// NewAt returns a Store rooted at the given directory. Used by tests.
func NewAt(path string) *Store { return &Store{path: path} }

func (s *Store) yamlPath() string {
	return filepath.Join(s.path, "config.yaml")
}

func (s *Store) legacyJSONPath() string {
	return filepath.Join(s.path, "profiles.json")
}

func (s *Store) ConfigDir() string {
	return s.path
}

type Prefs struct {
	ColorTheme    int  `json:"color_theme"`
	SplashSeen020 bool `json:"splash_seen_020"`
	ShellEnabled  bool `json:"shell_enabled"`
	// ShowUsername toggles the Accounts secondary column between email
	// (zero value / default) and the GitHub username.
	ShowUsername       bool   `json:"show_username"`
	ShellAlias         string `json:"shell_alias"`
	ShellAliasDisabled bool   `json:"shell_alias_disabled"` // zero value = enabled (default on)
	ArcadeHiScore      int    `json:"arcade_hi_score,omitempty"`
	ArcadeMode         bool   `json:"arcade_mode,omitempty"`
	// AutoPinDisabled turns off auto-pinning the active account to a repo once
	// it's been used there AutoPinThreshold times. Zero value = enabled (default on).
	AutoPinDisabled bool `json:"auto_pin_disabled"`
	// SkippedUpdate is the release the user answered "not now" to. The update
	// prompt doesn't reopen on its own for that version; the reminder in the
	// status line and the `u` key still work.
	SkippedUpdate string `json:"skipped_update,omitempty"`
	// AdvancedSettings shows every control on the Utilities and Settings tabs.
	// Zero value = the simple view.
	AdvancedSettings bool `json:"advanced_settings,omitempty"`
	// UseConfigOnlyManaged tracks whether gitswitch itself enabled
	// `git config --global user.useConfigOnly` so uninstall only unsets it if
	// gitswitch set it.
	UseConfigOnlyManaged bool `json:"use_config_only_managed,omitempty"`
}

// HasConfig reports whether a profile config file (config.yaml or legacy
// profiles.json) exists on disk, distinguishing a brand-new install from a
// user who deleted all profiles (config.yaml exists with profiles: []).
func (s *Store) HasConfig() bool {
	if _, err := os.Stat(s.yamlPath()); err == nil {
		return true
	}
	if _, err := os.Stat(s.legacyJSONPath()); err == nil {
		return true
	}
	return false
}

func (s *Store) prefsPath() string {
	return filepath.Join(s.path, "config.json")
}

func (s *Store) LoadPrefs() (Prefs, error) {
	data, err := os.ReadFile(s.prefsPath())
	if err != nil {
		if os.IsNotExist(err) {
			return Prefs{}, nil
		}
		return Prefs{}, err
	}
	var p Prefs
	if err := json.Unmarshal(data, &p); err != nil {
		return Prefs{}, err
	}
	if p.ColorTheme < 0 || p.ColorTheme >= 12 {
		p.ColorTheme = 0
	}
	if p.ShellAlias == "" {
		p.ShellAlias = "gs"
	}
	return p, nil
}

func (s *Store) SavePrefs(p Prefs) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.prefsPath(), data, 0600)
}

func (s *Store) Load() ([]Profile, error) {
	// Primary: config.yaml
	if data, err := os.ReadFile(s.yamlPath()); err == nil {
		var cf configFile
		if err := yaml.Unmarshal(data, &cf); err != nil {
			// config.yaml corrupt — try backups before giving up
			if bakData, bakErr := os.ReadFile(s.legacyJSONPath() + ".v1.bak"); bakErr == nil {
				return s.migrateFromJSON(bakData)
			}
			// Also try original profiles.json in case .v1.bak rename failed
			if jsonData, jsonErr := os.ReadFile(s.legacyJSONPath()); jsonErr == nil {
				return s.migrateFromJSON(jsonData)
			}
			return nil, fmt.Errorf("parse config.yaml: %w (no backup found)", err)
		}
		return cf.Profiles, nil
	}

	// Migration path: profiles.json exists, config.yaml does not
	data, err := os.ReadFile(s.legacyJSONPath())
	if err != nil {
		if os.IsNotExist(err) {
			return []Profile{}, nil
		}
		return nil, err
	}
	profiles, err := s.migrateFromJSON(data)
	if err != nil {
		return nil, err
	}
	// Write config.yaml atomically and rename old file
	if saveErr := s.Save(profiles); saveErr == nil {
		s.wasMigrated = true
		s.bakCreated = os.Rename(s.legacyJSONPath(), s.legacyJSONPath()+".v1.bak") == nil
	}
	return profiles, nil
}

func (s *Store) migrateFromJSON(data []byte) ([]Profile, error) {
	var raw []legacyProfile
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	profiles := make([]Profile, len(raw))
	for i, r := range raw {
		p := Profile{
			Nickname: r.Nickname,
			UserName: r.UserName,
			Email:    r.Email,
			SignKey:  r.SignKey,
			SSHKey:   r.SSHKey,
			GHUser:   r.GHUser,
			Active:   r.Active,
		}
		if p.UserName == "" && r.Name != "" {
			p.UserName = r.Name
		}
		if p.Nickname == "" && p.UserName != "" {
			p.Nickname = p.UserName
		}
		profiles[i] = p
	}
	return profiles, nil
}

func (s *Store) Save(profiles []Profile) error {
	cf := configFile{Version: 2, Profiles: profiles}
	data, err := yaml.Marshal(cf)
	if err != nil {
		return err
	}
	tmp := s.yamlPath() + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.yamlPath()); err != nil {
		// On Windows, Rename fails when the destination already exists.
		// Remove dest and retry once.
		_ = os.Remove(s.yamlPath())
		return os.Rename(tmp, s.yamlPath())
	}
	return nil
}

func (s *Store) Add(nickname, userName, email, signKey, sshKey, ghUser string) error {
	if err := ValidateProfile(nickname, userName, email, sshKey, ghUser); err != nil {
		return err
	}
	profiles, err := s.Load()
	if err != nil {
		return err
	}
	for _, p := range profiles {
		if p.Nickname == nickname {
			return fmt.Errorf("profile '%s' already exists", nickname)
		}
	}
	profiles = append(profiles, Profile{
		Nickname: nickname,
		UserName: userName,
		Email:    email,
		SignKey:  signKey,
		SSHKey:   sshKey,
		GHUser:   ghUser,
	})
	return s.Save(profiles)
}

func (s *Store) Update(nickname string, updated Profile) error {
	if err := ValidateProfile(updated.Nickname, updated.UserName, updated.Email, updated.SSHKey, updated.GHUser); err != nil {
		return err
	}
	profiles, err := s.Load()
	if err != nil {
		return err
	}
	for i, p := range profiles {
		if p.Nickname == nickname {
			updated.Active = p.Active
			profiles[i] = updated
			return s.Save(profiles)
		}
	}
	return fmt.Errorf("profile '%s' not found", nickname)
}

func (s *Store) Remove(nickname string) error {
	profiles, err := s.Load()
	if err != nil {
		return err
	}
	filtered := []Profile{}
	found := false
	for _, p := range profiles {
		if p.Nickname != nickname {
			filtered = append(filtered, p)
		} else {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("profile '%s' not found", nickname)
	}
	return s.Save(filtered)
}

func (s *Store) Get(nickname string) (*Profile, error) {
	profiles, err := s.Load()
	if err != nil {
		return nil, err
	}
	for _, p := range profiles {
		if p.Nickname == nickname {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("profile '%s' not found", nickname)
}

// GetByEmail returns the profile owning an email address, or nil if none does.
// Matching is case-insensitive: git config casing need not match what was saved.
// Used to recognise an identity gitswitch did not write (a hand-configured repo).
func (s *Store) GetByEmail(email string) *Profile {
	if email == "" {
		return nil
	}
	profiles, err := s.Load()
	if err != nil {
		return nil
	}
	for i := range profiles {
		if strings.EqualFold(profiles[i].Email, email) {
			return &profiles[i]
		}
	}
	return nil
}

func (s *Store) SetActive(nickname string) error {
	profiles, err := s.Load()
	if err != nil {
		return err
	}
	found := false
	for i := range profiles {
		profiles[i].Active = false
		if profiles[i].Nickname == nickname {
			profiles[i].Active = true
			found = true
		}
	}
	if !found {
		return fmt.Errorf("profile '%s' not found", nickname)
	}
	return s.Save(profiles)
}

func (s *Store) GetActive() (*Profile, error) {
	profiles, err := s.Load()
	if err != nil {
		return nil, err
	}
	for _, p := range profiles {
		if p.Active {
			return &p, nil
		}
	}
	return nil, nil
}
