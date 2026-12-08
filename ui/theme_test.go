package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/yodamad/heimdall/commons"
)

// TestMain pins the background lipgloss draws on, so that the tests of this package do not depend
// on what the terminal running them answers, nor on which test renders first : without it the
// first adaptive color to be rendered asks the terminal and pins whatever came back for all the
// others. Dark is the theme Heimdall was tuned for, so this freezes today's rendering.
func TestMain(m *testing.M) {
	lipgloss.SetHasDarkBackground(true)
	darkTheme = true
	os.Exit(m.Run())
}

// keepTheme puts the dark theme back once the test is over, so that one test does not decide the
// colors of the next. The profile goes back with it, as startTheme sets it for --no-color.
func keepTheme(t *testing.T) {
	t.Helper()
	keepProfile(t)
	theme, noColor := commons.Theme, commons.NoColor
	t.Cleanup(func() {
		commons.Theme, commons.NoColor = theme, noColor
		darkTheme = true
		lipgloss.SetHasDarkBackground(true)
	})
}

func TestStartThemeFollowsTheConfiguredTheme(t *testing.T) {
	for _, tc := range []struct {
		theme string
		dark  bool
	}{
		{commons.ThemeLight, false},
		{commons.ThemeDark, true},
	} {
		t.Run(tc.theme, func(t *testing.T) {
			keepTheme(t)
			useProfile(t, termenv.TrueColor)
			commons.NoColor = false
			// Started on the other theme, so that the case cannot pass while startTheme leaves
			// the theme as it found it
			darkTheme = !tc.dark
			lipgloss.SetHasDarkBackground(!tc.dark)
			commons.Theme = tc.theme

			startTheme()

			if darkTheme != tc.dark {
				t.Errorf("theme %q should start %s, got dark=%v", tc.theme, themeName(tc.dark), darkTheme)
			}
			// The terminal is never asked when the theme says which one it is
			if lipgloss.HasDarkBackground() != tc.dark {
				t.Errorf("theme %q should pin the background to dark=%v", tc.theme, tc.dark)
			}
		})
	}
}

// auto is the default, so it is the path almost every start takes : it must follow the terminal
// rather than the theme Heimdall happens to be tuned for.
func TestStartThemeFollowsTheTerminalWhenAuto(t *testing.T) {
	keepTheme(t)
	useProfile(t, termenv.TrueColor)
	commons.NoColor = false
	commons.Theme = commons.ThemeAuto
	// A pinned background is what lipgloss answers instead of asking the terminal, which a test
	// has none of : it stands for a light terminal here
	darkTheme = true
	lipgloss.SetHasDarkBackground(false)

	startTheme()

	if darkTheme {
		t.Error("auto on a light terminal should start in the light theme")
	}
}

// The ways there are to end up with no color : the flag, and everything which only shows in the
// profile, NO_COLOR, CLICOLOR=0 or TERM=dumb
var colorless = []struct {
	name    string
	noColor bool
	profile termenv.Profile
}{
	{"--no-color", true, termenv.TrueColor},
	{"colorless profile", false, termenv.Ascii},
}

// Having no color wins over everything : there is nothing left to draw a theme with
func TestStartThemeIgnoresTheThemeWithoutColors(t *testing.T) {
	for _, tc := range colorless {
		t.Run(tc.name, func(t *testing.T) {
			keepTheme(t)
			useProfile(t, tc.profile)
			commons.NoColor = tc.noColor
			commons.Theme = commons.ThemeLight
			// Started light, so that both the theme and the background have to be moved to pass
			darkTheme = false
			lipgloss.SetHasDarkBackground(false)

			startTheme()

			// Pinned, so that no adaptive color asks the terminal a question whose answer is dropped
			if !darkTheme || !lipgloss.HasDarkBackground() {
				t.Error("without colors the background should be pinned and the theme asked for ignored")
			}
		})
	}
}

func TestToggleThemeGoesFromOneToTheOtherAndBack(t *testing.T) {
	keepTheme(t)
	useProfile(t, termenv.TrueColor)
	commons.NoColor = false
	commons.Theme = commons.ThemeDark
	startTheme()

	if name := toggleTheme(); name != commons.ThemeLight {
		t.Errorf("the dark theme should switch to the light one, got %q", name)
	}
	if lipgloss.HasDarkBackground() {
		t.Error("the light theme should draw on a light background")
	}

	if name := toggleTheme(); name != commons.ThemeDark {
		t.Errorf("the light theme should switch back to the dark one, got %q", name)
	}
	if !lipgloss.HasDarkBackground() {
		t.Error("the dark theme should draw on a dark background")
	}
}

func TestToggleThemeDoesNothingWithoutColors(t *testing.T) {
	for _, tc := range colorless {
		t.Run(tc.name, func(t *testing.T) {
			keepTheme(t)
			useProfile(t, tc.profile)
			commons.NoColor = tc.noColor
			startTheme()

			if name := toggleTheme(); name != "" {
				t.Errorf("there is no theme to switch to without colors, got %q", name)
			}
			if !darkTheme || !lipgloss.HasDarkBackground() {
				t.Error("without colors the background should be left alone")
			}
		})
	}
}

// The t key is what the user presses : it must flip the theme and say which one is now in force,
// so that the switch is never silent on a terminal where the colors are hard to tell apart.
func TestTheTKeySwitchesTheThemeAndSaysSo(t *testing.T) {
	keepTheme(t)
	useProfile(t, termenv.TrueColor)
	commons.NoColor = false
	commons.Theme = commons.ThemeDark
	startTheme()

	m := newModel(t.TempDir()+"/", 1)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})

	press(m, "t")
	if darkTheme {
		t.Error("the t key should switch to the light theme")
	}
	if !strings.Contains(m.status, commons.ThemeLight) {
		t.Errorf("the notice should name the theme switched to : %q", m.status)
	}

	press(m, "t")
	if !darkTheme {
		t.Error("the t key should switch back to the dark theme")
	}
	if !strings.Contains(m.status, commons.ThemeDark) {
		t.Errorf("the notice should name the theme switched back to : %q", m.status)
	}
}

func TestTheTKeySaysWhenThereIsNoThemeToSwitch(t *testing.T) {
	for _, tc := range colorless {
		t.Run(tc.name, func(t *testing.T) {
			keepTheme(t)
			useProfile(t, tc.profile)
			commons.NoColor = tc.noColor
			startTheme()

			m := newModel(t.TempDir()+"/", 1)
			m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})

			press(m, "t")
			if !darkTheme {
				t.Error("without colors the theme should be left alone")
			}
			if !strings.Contains(m.status, "no theme to switch") {
				t.Errorf("the notice should say why nothing happened : %q", m.status)
			}
		})
	}
}

// The t key is a key of the list : it must stay typeable where text is expected
func TestTIsTypedInThePrompts(t *testing.T) {
	keepTheme(t)
	useProfile(t, termenv.TrueColor)
	commons.NoColor = false
	commons.Theme = commons.ThemeDark
	startTheme()

	m := newModel(t.TempDir()+"/", 1)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})

	// The filter starts empty, the dir prompt starts on the folder being looked in
	for _, tc := range []struct {
		name  string
		open  string
		value func() string
	}{
		{"filter", "/", func() string { return m.filter.Value() }},
		{"dir", "d", func() string { return m.dirInput.Value() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			press(m, tc.open, "t")
			if !strings.HasSuffix(tc.value(), "t") {
				t.Errorf("t should be typed in the %s prompt, got %q", tc.name, tc.value())
			}
			if !darkTheme {
				t.Errorf("typing t in the %s prompt should not switch the theme", tc.name)
			}
			press(m, "esc")
		})
	}
}
