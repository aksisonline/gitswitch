package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// minPanelWidth is the panel's preferred minimum content width — used when the
// terminal has room for it. Narrower terminals get a narrower panel.
const minPanelWidth = 72
const maxPanelWidth = 120

// ThemeColors holds the four mutable colors per palette.
type ThemeColors struct {
	Primary   Color
	Accent    Color
	Highlight Color
	Error     Color
}

var normalThemes = [12]ThemeColors{
	{"141", "84", "226", "196"},  // 0: Default (original)
	{"39", "51", "123", "203"},   // 1: Ocean
	{"208", "220", "214", "196"}, // 2: Sunset
	{"34", "118", "154", "196"},  // 3: Forest
	{"255", "250", "245", "203"}, // 4: Mono
	{"213", "207", "219", "196"}, // 5: Rose
	{"51", "195", "159", "203"},  // 6: Arctic
	{"226", "214", "220", "196"}, // 7: Gold
	{"165", "177", "183", "196"}, // 8: Violet
	{"196", "202", "226", "196"}, // 9: Ember
	{"46", "40", "82", "196"},    // 10: Matrix
	{"111", "153", "195", "203"}, // 11: Steel
}

var themeNames = [12]string{
	"Default", "Ocean", "Sunset", "Forest",
	"Mono", "Rose", "Arctic", "Gold",
	"Violet", "Ember", "Matrix", "Steel",
}

// ThemePromptColor returns the ANSI 256-color index string for the primary
// color of the given theme index. Safe to call from outside the TUI.
func ThemePromptColor(index int) string {
	if index < 0 || index >= len(normalThemes) {
		index = 0
	}
	return string(normalThemes[index].Primary)
}

// ThemeColorsFor returns the palette currently used by the TUI. Commands with
// their own terminal views use it so they follow the user's selected theme too.
func ThemeColorsFor(index int, arcade bool) ThemeColors {
	if arcade {
		return arcadeTheme
	}
	if index < 0 || index >= len(normalThemes) {
		index = 0
	}
	return normalThemes[index]
}

var arcadeTheme = ThemeColors{
	Primary:   "226", // pac yellow
	Accent:    "214", // coin gold
	Highlight: "51",  // ghost cyan
	Error:     "196", // ghost red
}

// Arcade-specific fixed colors — always the same regardless of palette.
var (
	arcadeMazeBlue    = Color("27")
	arcadeGhostRed    = Color("196")
	arcadeGhostPink   = Color("213")
	arcadeGhostCyan   = Color("51")
	arcadeGhostOrange = Color("208")
	arcadeFrightened  = Color("21") // dark blue (frightened ghosts)
	arcadeFrightWhite = Color("255")
)

// Mutable color vars — reassigned by applyTheme. Default = original theme.
var (
	colorPurple  = Color("141")
	colorGreen   = Color("84")
	colorYellow  = Color("226")
	colorDim     = Color("241") // fixed
	colorRed     = Color("196")
	colorWhite   = Color("255") // fixed
	colorBgHover = Color("237") // fixed
	colorBgChip  = Color("236") // fixed (chip background)
	isArcadeMode = false
)

// Width-independent styles — rebuilt by applyTheme.
var (
	styleTitle = lipgloss.NewStyle().Bold(true).Foreground(colorPurple)
	styleBrand = lipgloss.NewStyle().Foreground(colorDim)

	styleBrandLink = lipgloss.NewStyle().
			Foreground(colorGreen).
			Underline(true)

	styleCurrent      = lipgloss.NewStyle().Foreground(colorDim)
	styleCurrentVal   = lipgloss.NewStyle().Foreground(colorWhite).Bold(true)
	styleCheckmark    = lipgloss.NewStyle().Foreground(colorGreen)
	styleScopeMark    = lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	styleItemDim      = lipgloss.NewStyle().Foreground(colorDim)
	styleItemInactive = lipgloss.NewStyle().Foreground(colorWhite)
	styleRibbonActive = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	styleRibbonCursor = lipgloss.NewStyle().Foreground(colorPurple).Bold(true)

	styleFooter    = lipgloss.NewStyle().Foreground(colorDim)
	styleFooterKey = lipgloss.NewStyle().Foreground(colorYellow)

	styleFormTitle        = lipgloss.NewStyle().Foreground(colorGreen)
	styleInputLabel       = lipgloss.NewStyle().Foreground(colorDim)
	styleInputLabelActive = lipgloss.NewStyle().Foreground(colorPurple).Bold(true)
	styleFieldCounter     = lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	styleDeleteTitle      = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	styleDivider          = lipgloss.NewStyle().Foreground(colorPurple)

	styleChipUpdate = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	styleChipBonus  = lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	styleScore      = lipgloss.NewStyle().Foreground(colorWhite).Bold(true)
	styleScoreLabel = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
)

// applyTheme reassigns color vars and rebuilds dependent style vars.
// Call at the start of View() with the current theme.
func applyTheme(tc ThemeColors, arcade bool) {
	isArcadeMode = arcade
	colorPurple = tc.Primary
	colorGreen = tc.Accent
	colorYellow = tc.Highlight
	colorRed = tc.Error

	styleTitle = lipgloss.NewStyle().Bold(true).Foreground(colorPurple)
	styleBrandLink = lipgloss.NewStyle().Foreground(colorGreen).Underline(true)
	styleCheckmark = lipgloss.NewStyle().Foreground(colorGreen)
	styleScopeMark = lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	styleRibbonActive = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	styleRibbonCursor = lipgloss.NewStyle().Foreground(colorPurple).Bold(true)
	styleFooterKey = lipgloss.NewStyle().Foreground(colorYellow)
	styleFormTitle = lipgloss.NewStyle().Foreground(colorGreen)
	styleInputLabelActive = lipgloss.NewStyle().Foreground(colorPurple).Bold(true)
	styleFieldCounter = lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	styleDeleteTitle = lipgloss.NewStyle().Bold(true).Foreground(colorRed)
	styleDivider = lipgloss.NewStyle().Foreground(colorPurple)
	styleChipUpdate = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	styleChipBonus = lipgloss.NewStyle().Foreground(colorYellow).Bold(true)
	styleScore = lipgloss.NewStyle().Foreground(colorWhite).Bold(true)
	styleScoreLabel = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
}

// Width-dependent styles — read current vars at call time.

func stylePanelBorder(w int) lipgloss.Style {
	border := lipgloss.RoundedBorder()
	if isArcadeMode {
		border = lipgloss.DoubleBorder()
	}
	return lipgloss.NewStyle().
		Border(border).
		BorderForeground(colorPurple).
		Width(w + 2). // lipgloss v2 counts the border inside Width
		PaddingLeft(1).
		PaddingRight(1)
}

func styleItemActive(w int) lipgloss.Style {
	return lipgloss.NewStyle().
		Background(colorBgHover).
		Foreground(colorYellow).
		Bold(true).
		Width(w)
}

func styleInputActive(w int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.ThickBorder()).
		BorderForeground(colorPurple).
		Width(w + 2).
		PaddingLeft(1)
}

func styleInputInactive(w int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorDim).
		Width(w + 2).
		PaddingLeft(1)
}

func styleChipBox() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(colorBgChip).
		Foreground(colorGreen).
		Bold(true).
		Padding(0, 1)
}

// divider draws the panel separator spanning the usable inner width.
// w is the panel width (panelWidth); the border's L/R padding consumes 2
// columns, so the rule itself is w-2 wide. Normal mode uses a dashed pattern;
// arcade mode draws pellet dots.
func divider(w int) string {
	iw := w - 2
	if iw < 1 {
		iw = 1
	}
	if isArcadeMode {
		dots := ""
		for i := 0; i < iw; i += 2 {
			dots += "·"
			if i+1 < iw {
				dots += " "
			}
		}
		return styleDivider.Render(dots)
	}
	return styleDivider.Render(strings.Repeat("┄", iw))
}

// Color is a terminal colour given as an ANSI-256 index ("141") or hex
// ("#ff8800"). lipgloss v2 made its Color a constructor rather than a type, so
// this keeps the palette tables readable while still satisfying color.Color.
type Color string

// RGBA implements color.Color.
func (c Color) RGBA() (r, g, b, a uint32) { return lipgloss.Color(string(c)).RGBA() }
