package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/yodamad/heimdall/commons"
)

// The TUI is drawn in one of two themes, which are the two sides of every color of styles.go.
// Switching one for the other is telling lipgloss which background it draws on : an adaptive
// color picks its side at every render, so the next one repaints the whole screen. Nothing else
// has to be rebuilt, and no style is kept per theme.
//
// Which theme it is, is decided once and in this file only : having no color at all comes first,
// as it leaves nothing to color, then the theme of the configuration file, then the terminal
// itself. The t key flips it afterwards.

// darkTheme is the theme in force. It is the answer to the question lipgloss would have to ask
// the terminal again, so it is kept here and never read back from lipgloss : asking is what
// triggers the detection. Written from the bubbletea loop only, by startTheme and toggleTheme.
var darkTheme = true

// startTheme settles the theme the TUI opens in, and pins it. It has to be called before the
// program takes over the screen : reading the background of a terminal is a question written to
// stdout whose answer is read back from it, which cannot be done once the alternate screen is up
// and bubbletea owns the input.
func startTheme() {
	if commons.NoColor {
		lipgloss.SetColorProfile(termenv.Ascii)
	}
	if asciiProfile() {
		// Pinned although nothing is colored : an adaptive color still asks the renderer which
		// background it is on before the profile gets to drop the color, so without this the
		// first render would ask the terminal a question nobody uses the answer to. The theme is
		// set with it, so that it never disagrees with the background which is pinned.
		darkTheme = true
		lipgloss.SetHasDarkBackground(true)
		return
	}

	switch commons.Theme {
	case commons.ThemeLight:
		darkTheme = false
	case commons.ThemeDark:
		darkTheme = true
	default:
		// The terminals which do not answer are taken to be dark, which is what lipgloss falls
		// back to and what Heimdall was tuned for. The theme of the configuration file is the
		// way out for a light terminal which stays silent.
		darkTheme = lipgloss.HasDarkBackground()
	}
	lipgloss.SetHasDarkBackground(darkTheme)
}

// toggleTheme goes from one theme to the other and says which one is now in force. It returns
// nothing to say when there is no theme to switch, which is when nothing can be colored : the
// profile is asked, as --no-color is only one of the ways there, see asciiProfile.
func toggleTheme() string {
	if asciiProfile() {
		return ""
	}
	darkTheme = !darkTheme
	lipgloss.SetHasDarkBackground(darkTheme)
	return themeName(darkTheme)
}

// surfaceHex is the side of surfaceColor the theme in force draws on. It is read as a string
// rather than through lipgloss because painting needs the escape sequence itself, see
// surface.go : lipgloss resolves an AdaptiveColor only while rendering a style.
func surfaceHex() string {
	if darkTheme {
		return surfaceColor.Dark
	}
	return surfaceColor.Light
}

// textHex is the side of textColor the theme in force writes in. Read as a string for the same
// reason surfaceHex is : the ink is stated by painting, which needs the escape sequence itself.
func textHex() string {
	if darkTheme {
		return textColor.Dark
	}
	return textColor.Light
}

// themeName is what a theme is called, both to the user and in the configuration file
func themeName(dark bool) string {
	if dark {
		return commons.ThemeDark
	}
	return commons.ThemeLight
}

// switchTheme is the t key : it flips the theme and says so on the notice line. Nothing is
// written down, as the d and the +/- keys write neither the work directory nor the depth : the
// next start reads the theme of the configuration file again.
func (m *model) switchTheme() {
	name := toggleTheme()
	if name == "" {
		m.status = "Colors are off, so there is no theme to switch"
		return
	}
	// The list, the details and the run panel are rendered again at every key, the activity pane
	// only when a line comes in : it is repainted here so that it does not sit in the colors of
	// the theme before while nothing is happening.
	m.syncLogView()
	m.status = "Switched to the " + name + " theme, t to go back"
}
