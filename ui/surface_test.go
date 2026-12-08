package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/yodamad/heimdall/commons"
)

// keepProfile puts the color profile back once the test is over. Painting needs a profile which
// takes colors, and the tests of this package run with their output on a pipe, where termenv
// picks Ascii : a test which forces one has to hand it back, or the next one paints when it
// expects not to.
func keepProfile(t *testing.T) {
	t.Helper()
	profile := lipgloss.ColorProfile()
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
}

func TestSurfaceIsNotPaintedWithoutColors(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	commons.NoColor = true

	frame := "one\ntwo"
	if got := paintSurface(frame, 40); got != frame {
		t.Fatalf("--no-color painted the frame: %q", got)
	}
	if strings.Contains(paintSurface(frame, 40), "\x1b") {
		t.Fatal("--no-color left an escape sequence in the frame")
	}
}

func TestSurfaceIsNotPaintedOnATerminalWithoutColors(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.Ascii)
	commons.NoColor = false

	frame := "one\ntwo"
	if got := paintSurface(frame, 40); got != frame {
		t.Fatalf("an Ascii terminal was painted: %q", got)
	}
}

func TestSurfaceFillsEveryLineToTheFullWidth(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	commons.NoColor = false

	const width = 30
	// A frame whose lines are all of different lengths, one of them empty and one of them
	// holding a color, which is the case the padding has to count by what it shows
	frame := strings.Join([]string{
		"a short line",
		"",
		dimStyle.Render("colored") + " and more",
		strings.Repeat("x", width-1),
	}, "\n")

	for i, line := range strings.Split(paintSurface(frame, width), "\n") {
		if got := lipgloss.Width(line); got != width {
			t.Errorf("line %d is %d wide, want %d", i, got, width)
		}
	}
}

func TestSurfaceIsStatedAgainAfterEveryReset(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	commons.NoColor = false

	// lipgloss ends a span with a full reset, which drops the background: what follows it on the
	// line would be drawn on the terminal instead of on the surface. Every reset but the one
	// closing the line has to be followed by the surface again.
	line := "before " + dimStyle.Render("span") + " after " + dimStyle.Render("span") + " tail"
	painted := paintSurface(line, 60)
	seq := surfaceSeq()
	if seq == "" {
		t.Fatal("the surface has no sequence, so this test would prove nothing")
	}
	if !strings.HasPrefix(painted, seq) {
		t.Error("the line does not open on the surface")
	}
	if !strings.HasSuffix(painted, ansiReset) {
		t.Error("the line does not close with a reset")
	}
	body := strings.TrimSuffix(painted, ansiReset)
	for _, part := range strings.Split(body, ansiReset)[1:] {
		if !strings.HasPrefix(part, seq) {
			t.Errorf("a reset is not followed by the surface, leaving a hole: %q", show(part))
		}
	}
}

func TestSurfaceLeavesALineLongerThanTheWidthAlone(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	commons.NoColor = false

	long := strings.Repeat("y", 50)
	painted := paintSurface(long, 10)
	if !strings.Contains(painted, long) {
		t.Error("a line longer than the width was cut, which would eat an escape sequence")
	}
}

func TestSurfaceHexFollowsTheThemeInForce(t *testing.T) {
	keepTheme(t)

	darkTheme = true
	if got := surfaceHex(); got != surfaceColor.Dark {
		t.Errorf("the dark theme draws on %s, want %s", got, surfaceColor.Dark)
	}
	darkTheme = false
	if got := surfaceHex(); got != surfaceColor.Light {
		t.Errorf("the light theme draws on %s, want %s", got, surfaceColor.Light)
	}
}

func TestTextHexFollowsTheThemeInForce(t *testing.T) {
	keepTheme(t)

	darkTheme = true
	if got := textHex(); got != textColor.Dark {
		t.Errorf("the dark theme writes in %s, want %s", got, textColor.Dark)
	}
	darkTheme = false
	if got := textHex(); got != textColor.Light {
		t.Errorf("the light theme writes in %s, want %s", got, textColor.Light)
	}
}

// TestTheSurfaceStatesItsInkAsWellAsItsBackground pins the pair : a background on its own leaves
// everything with no Foreground of its own in the foreground of the terminal, which is what made
// the light theme unreadable on a dark terminal.
func TestTheSurfaceStatesItsInkAsWellAsItsBackground(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	commons.NoColor = false

	// Every profile, not only TrueColor : the background and the ink are joined into one SGR
	// sequence, and the two parts are short numerics on the degraded profiles, where a missing
	// joiner or a stray CSI would be a truncated sequence the terminal swallows the next
	// character for. Asserted whole rather than by substring, which a malformed join satisfies.
	for _, p := range []struct {
		name    string
		profile termenv.Profile
	}{{"truecolor", termenv.TrueColor}, {"ansi256", termenv.ANSI256}, {"ansi", termenv.ANSI}} {
		profile := p.profile
		for _, theme := range []struct {
			name string
			dark bool
		}{{commons.ThemeDark, true}, {commons.ThemeLight, false}} {
			t.Run(p.name+"/"+theme.name, func(t *testing.T) {
				lipgloss.SetColorProfile(profile)
				darkTheme = theme.dark
				lipgloss.SetHasDarkBackground(theme.dark)

				want := termenv.CSI +
					profile.Color(surfaceHex()).Sequence(true) + ";" +
					profile.Color(textHex()).Sequence(false) + "m"
				if got := surfaceSeq(); got != want {
					t.Errorf("the surface is stated as %q, want %q", show(got), show(want))
				}
			})
		}
	}
}

func TestTheTwoThemesWriteInDifferentInks(t *testing.T) {
	keepTheme(t)

	darkTheme = true
	dark := textHex()
	darkTheme = false
	if light := textHex(); light == dark {
		t.Errorf("both themes write in %s, so switching leaves the text as it was", light)
	}
}

// TestEveryLineOfAFrameCarriesTheInk is the regression test for the defect : a frame the model
// really composed is read line by line, on both themes, and every line has to open on the ink.
// It catches the ink being dropped from painting again, which is what the defect was. It does
// not catch a leaf style setting a foreground of its own which is wrong for the theme : nothing
// here reads the styles, and that one is held by the palette rules at the top of styles.go.
func TestEveryLineOfAFrameCarriesTheInk(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)

	for _, theme := range []string{commons.ThemeDark, commons.ThemeLight} {
		t.Run(theme, func(t *testing.T) {
			commons.NoColor = false
			commons.Theme = theme
			startTheme()
			ink := lipgloss.ColorProfile().Color(textHex()).Sequence(false)

			m := newModel(t.TempDir()+"/", 1)
			m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
			for i, line := range strings.Split(m.View(), "\n") {
				if !strings.Contains(line, ink) {
					t.Errorf("line %d is left in the foreground of the terminal: %q", i, show(line))
				}
			}
		})
	}
}

// show makes an escape sequence readable in a failure message
func show(s string) string {
	return strings.ReplaceAll(s, "\x1b", "<ESC>")
}

// TestAWholeFrameIsPaintedEdgeToEdge is the one which says the feature works: paintSurface is
// checked on its own above, but what matters is that a frame the model really composed comes out
// with every line of every pane filled. A line short of the width is a strip of the terminal
// showing through, which is the whole defect this replaces.
func TestAWholeFrameIsPaintedEdgeToEdge(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)

	const width = 100
	for _, theme := range []string{commons.ThemeDark, commons.ThemeLight} {
		t.Run(theme, func(t *testing.T) {
			commons.NoColor = false
			commons.Theme = theme
			startTheme()
			m := newModel(t.TempDir()+"/", 1)
			m.Update(tea.WindowSizeMsg{Width: width, Height: 24})

			// The list, the help and the credentials screens are composed differently, so each
			// one is rendered rather than only the one the model opens on
			for _, screen := range []struct {
				name string
				key  string
			}{{"list", ""}, {"help", "?"}, {"credentials", "c"}} {
				if screen.key != "" {
					press(m, screen.key)
				}
				for i, line := range strings.Split(m.View(), "\n") {
					if got := lipgloss.Width(line); got != width {
						t.Errorf("%s: line %d is %d wide, want %d: %q",
							screen.name, i, got, width, show(line))
					}
				}
				if screen.key != "" {
					press(m, "esc")
				}
			}
		})
	}
}

func TestAWholeFrameIsNotPaintedWithoutColors(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	commons.NoColor = true
	startTheme()

	m := newModel(t.TempDir()+"/", 1)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	if strings.Contains(m.View(), "\x1b") {
		t.Error("--no-color painted the frame")
	}
}

func TestTheUrgentStatesAreDrawnBold(t *testing.T) {
	// Weight is what carries urgency, and it is also what lets stateBroken keep its red: bold
	// text only has to clear 3:1 on the cursor band, where the red reads at 3.99:1. If the bold
	// goes, the red is under the bar and has to be lightened.
	for st, want := range map[state]bool{
		stateBroken:  true,
		stateBehind:  true,
		stateDirty:   false,
		stateAhead:   false,
		stateClean:   false,
		stateLoading: false,
	} {
		if got := stateStyle(st).GetBold(); got != want {
			t.Errorf("%s is bold=%v, want %v", stateNames[st], got, want)
		}
	}
}

func TestEveryStateHasAColorOnBothThemes(t *testing.T) {
	// A missing side is neither a compile error nor a failing render, only a color missing on one
	// theme, so it is checked here instead
	for st := range stateNames {
		color, ok := stateColors[st]
		if !ok {
			t.Errorf("%s has no color", stateNames[st])
			continue
		}
		if color.Light == "" || color.Dark == "" {
			t.Errorf("%s is %+v, which leaves one theme without a color", stateNames[st], color)
		}
	}
}

// TestEveryColorOfTheFrameHasBothSides guards the rule styles.go states : a missing side is
// neither a compile error nor a failing render, only a color falling back to the terminal on one
// theme. The state colors have their own test, these are the ones the frame itself is made of.
func TestEveryColorOfTheFrameHasBothSides(t *testing.T) {
	for name, color := range map[string]lipgloss.AdaptiveColor{
		"the surface":      surfaceColor,
		"the ink":          textColor,
		"the cursor band":  cursorColor,
		"what is dim":      dimColor,
		"what is selected": selectColor,
	} {
		if color.Light == "" || color.Dark == "" {
			t.Errorf("%s is %+v, which leaves one theme without a color", name, color)
		}
	}
}

func TestTheTwoThemesPaintDifferentSurfaces(t *testing.T) {
	keepTheme(t)
	keepProfile(t)
	lipgloss.SetColorProfile(termenv.TrueColor)
	commons.NoColor = false

	darkTheme = true
	lipgloss.SetHasDarkBackground(true)
	dark := surfaceSeq()
	darkTheme = false
	lipgloss.SetHasDarkBackground(false)
	light := surfaceSeq()

	if dark == "" || light == "" {
		t.Fatal("a theme paints nothing")
	}
	if dark == light {
		t.Error("both themes paint the same surface, so switching paints nothing")
	}
}
