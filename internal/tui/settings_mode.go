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
// 2 shell alias.
func (m Model) settingsItems() []int {
	if m.advanced {
		return []int{0, 1, 2}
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

// editorChoice is one entry in the editor picker.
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

// editorChoices lists every editor installed here, led by $VISUAL / $EDITOR
// when one is set.
func editorChoices() []editorChoice {
	var out []editorChoice
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" {
			out = append(out, editorChoice{label: v + "  ($" + env + ")", cmd: v})
			break
		}
	}
	for _, c := range editorCandidates {
		if _, err := exec.LookPath(c.bin); err == nil {
			dup := false
			for _, o := range out {
				dup = dup || o.cmd == c.cmd
			}
			if !dup {
				out = append(out, editorChoice{label: c.cmd, cmd: c.cmd})
			}
		}
	}
	return out
}

// resolveEditor picks the command to run when no choice was made: $VISUAL,
// else $EDITOR, else a sensible default for this OS.
func resolveEditor() string {
	for _, c := range []string{os.Getenv("VISUAL"), os.Getenv("EDITOR")} {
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
