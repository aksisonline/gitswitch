package main

import (
	"bytes"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
)

// Palette mirrors internal/install/wizard.go and internal/tui/styles.go.
var (
	cPrimary   = lipgloss.Color("141") // purple
	cAccent    = lipgloss.Color("84")  // green
	cHighlight = lipgloss.Color("226") // yellow
	cDim       = lipgloss.Color("241") // gray
	cRed       = lipgloss.Color("196") // red
)

// outProfile is what the terminal on stdout can show. lipgloss v2 always emits
// full-colour escapes, so plain-text commands run their output through it:
// piped output and NO_COLOR stay clean, and 16/256-colour terminals get
// colours they can draw.
var outProfile = colorprofile.Detect(os.Stdout, os.Environ())

// paint renders s with st, downgraded to what stdout supports.
func paint(st lipgloss.Style, s string) string {
	var buf bytes.Buffer
	w := &colorprofile.Writer{Forward: &buf, Profile: outProfile}
	if _, err := w.WriteString(st.Render(s)); err != nil {
		return s
	}
	return buf.String()
}

func styleOK(s string) string   { return paint(lipgloss.NewStyle().Foreground(cAccent), s) }
func styleWarn(s string) string { return paint(lipgloss.NewStyle().Foreground(cHighlight), s) }
func styleErr(s string) string  { return paint(lipgloss.NewStyle().Foreground(cRed), s) }
func styleDim(s string) string  { return paint(lipgloss.NewStyle().Foreground(cDim), s) }
