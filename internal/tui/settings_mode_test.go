package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/aksisonline/gitswitch/internal/storage"
)

func TestSimpleViewHidesAdvancedItemsAndAKeyReveals(t *testing.T) {
	m := screenModel(t, StateList, 1, 100, 40, false)
	simple := ansi.Strip(m.View())
	for _, want := range []string{"Shell Integration", "Pre-commit Guard"} {
		if !strings.Contains(simple, want) {
			t.Errorf("simple Utilities missing %q", want)
		}
	}
	for _, hidden := range []string{"Session Isolation", "HTTPS Credential Helper", "Auto-pin Repeat Repos"} {
		if strings.Contains(simple, hidden) {
			t.Errorf("simple Utilities should hide %q", hidden)
		}
	}

	m.utilityFocus = 4
	next := pressKey(t, m, "a")
	if !next.advanced {
		t.Fatal("a did not switch to the advanced view")
	}
	if !strings.Contains(ansi.Strip(next.View()), "Session Isolation") {
		t.Error("advanced Utilities should show Session Isolation")
	}
	back := pressKey(t, next, "a")
	if back.advanced {
		t.Fatal("a did not switch back to the simple view")
	}
	// Persisted.
	prefs, _ := back.store.LoadPrefs()
	if prefs.AdvancedSettings {
		t.Error("simple view was not saved")
	}
}

func TestSimpleSettingsOnlyShowsTheme(t *testing.T) {
	m := screenModel(t, StateList, 2, 100, 40, false)
	m.settingsFocus = 2 // stale focus on a hidden item
	got := ansi.Strip(m.View())
	if !strings.Contains(got, "Theme") {
		t.Error("simple Settings should show Theme")
	}
	for _, hidden := range []string{"Config Location", "Shell Alias"} {
		if strings.Contains(got, hidden) {
			t.Errorf("simple Settings should hide %q", hidden)
		}
	}
	m.advanced = true
	adv := ansi.Strip(m.View())
	for _, want := range []string{"Config Location", "Theme", "Shell Alias"} {
		if !strings.Contains(adv, want) {
			t.Errorf("advanced Settings missing %q", want)
		}
	}
}

func TestEditEntersPickerWhenSeveralEditors(t *testing.T) {
	t.Setenv("VISUAL", "myeditor")
	m := screenModel(t, StateList, 2, 100, 40, false)
	m.advanced = true
	m.settingsFocus = 0
	next := pressKey(t, m, "enter")
	if next.state != StateEditorPick {
		t.Fatalf("state = %d, want editor picker", next.state)
	}
	if got := next.editorOptions[0].cmd; got != "myeditor" {
		t.Errorf("first option = %q, want $VISUAL", got)
	}
	if !strings.Contains(ansi.Strip(next.View()), "myeditor") {
		t.Error("picker should list the editors")
	}
	if esc := pressKey(t, next, "esc"); esc.state != StateList {
		t.Error("esc should close the picker")
	}
}

func TestResolveEditorFollowsEnv(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "nano")
	if got := resolveEditor(); got != "nano" {
		t.Errorf("should follow $EDITOR, got %q", got)
	}
	t.Setenv("VISUAL", "hx")
	if got := resolveEditor(); got != "hx" {
		t.Errorf("$VISUAL should win over $EDITOR, got %q", got)
	}
}

func pressKey(t *testing.T, m Model, key string) Model {
	t.Helper()
	var msg tea.KeyMsg
	switch key {
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
	next, _ := m.Update(msg)
	return next.(Model)
}

var _ = storage.Prefs{}
