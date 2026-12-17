package tui

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Simple vs Advanced view. Simple shows what most people need; Advanced shows
// every control. The choice is remembered (storage.Prefs.AdvancedSettings).
//
// Focus fields (utilityFocus, settingsFocus) always hold the item's ORIGINAL
// index; the visible lists below map screen position <-> original index.

// utilItems lists the Utilities items shown, as indices into utilItemSpecs.
func (m Model) utilItems() []int {
	if m.advanced {
		return []int{0, 1, 2, 3, 4}
	}
	return []int{0, 4} // shell integration, commit guard
}

// settingsItems lists the Settings items shown: 0 config file, 1 theme,
// 2 shell alias, 3 editor.
func (m Model) settingsItems() []int {
	if m.advanced {
		return []int{0, 1, 2, 3}
	}
	return []int{1} // theme
}

// posOf returns where original index v sits in list, or 0 if it isn't shown.
func posOf(list []int, v int) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return 0
}

// stepIn moves from original index cur by delta positions within list,
// wrapping when wrap is set, otherwise stopping at the ends.
func stepIn(list []int, cur, delta int, wrap bool) int {
	p := posOf(list, cur) + delta
	n := len(list)
	if wrap {
		p = ((p % n) + n) % n
	} else {
		p = min(max(p, 0), n-1)
	}
	return list[p]
}

// toggleAdvanced flips Simple/Advanced and keeps focus on something visible.
func (m *Model) toggleAdvanced() {
	m.advanced = !m.advanced
	m.utilityFocus = m.utilItems()[posOf(m.utilItems(), m.utilityFocus)]
	m.settingsFocus = m.settingsItems()[posOf(m.settingsItems(), m.settingsFocus)]
	if m.advanced {
		m.statusMsg = "advanced view — every control is shown"
	} else {
		m.statusMsg = "simple view — press a for advanced"
	}
	m.statusIsErr = false
	if err := m.savePrefs(); err != nil {
		m.statusMsg = "could not save: " + err.Error()
		m.statusIsErr = true
	}
}

// editorChoice is one entry in the Editor setting.
type editorChoice struct {
	label string // shown in the TUI
	cmd   string // command line to run; "" means follow $VISUAL / $EDITOR
}

// editorCandidates are tried in order; only ones found on PATH are offered.
// "edit" is Microsoft Edit (msedit).
var editorCandidates = []struct{ bin, cmd string }{
	{"edit", "edit"}, {"msedit", "msedit"}, {"nano", "nano"}, {"micro", "micro"},
	{"hx", "hx"}, {"nvim", "nvim"}, {"vim", "vim"}, {"vi", "vi"},
	{"code", "code --wait"}, {"notepad", "notepad"},
}

// editorChoices lists "automatic" plus every editor installed here.
func editorChoices() []editorChoice {
	out := []editorChoice{{label: "automatic ($VISUAL / $EDITOR)"}}
	for _, c := range editorCandidates {
		if _, err := exec.LookPath(c.bin); err == nil {
			out = append(out, editorChoice{label: c.cmd, cmd: c.cmd})
		}
	}
	return out
}

// cycleEditor moves the saved editor choice by delta and saves it.
func (m *Model) cycleEditor(delta int) {
	choices := editorChoices()
	cur := 0
	for i, c := range choices {
		if c.cmd == m.editor {
			cur = i
		}
	}
	n := len(choices)
	next := choices[((cur+delta)%n+n)%n]
	m.editor = next.cmd
	m.statusIsErr = false
	m.statusMsg = "editor: " + next.label
	if err := m.savePrefs(); err != nil {
		m.statusMsg = "editor: " + next.label + " — could not save: " + err.Error()
		m.statusIsErr = true
	}
}

// editorLabel describes the current editor choice for the Settings row.
func (m Model) editorLabel() string {
	if m.editor == "" {
		return "automatic (" + resolveEditor("") + ")"
	}
	return m.editor
}

// resolveEditor picks the command to run: the saved choice, else $VISUAL,
// else $EDITOR, else a sensible default for this OS.
func resolveEditor(saved string) string {
	for _, c := range []string{saved, os.Getenv("VISUAL"), os.Getenv("EDITOR")} {
		if strings.TrimSpace(c) != "" {
			return strings.TrimSpace(c)
		}
	}
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	return "vi"
}

// viewToggleHint is the footer label for the `a` key.
func (m Model) viewToggleHint() string {
	if m.advanced {
		return "simple"
	}
	return "advanced"
}
