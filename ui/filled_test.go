package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// drawWith draws as a terminal of this profile does. The --no-color flag is left alone : NO_COLOR
// or TERM=dumb lead to the one with no color without it.
func drawWith(t *testing.T, profile termenv.Profile) {
	t.Helper()
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(profile)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
}

func TestWhatIsFilledIsBracketedWithoutColors(t *testing.T) {
	drawWith(t, termenv.Ascii)
	// Too short for the run panel, so that the header keeps the count
	m := runningModel(t, 110, 10, 8, 5)

	header := m.headerLine()
	for _, want := range []string{" [Heimdall] ", "[⟳ pulling 3 of 8]"} {
		if !strings.Contains(header, want) {
			t.Errorf("header %q should hold %q", header, want)
		}
	}
	if got := lipgloss.Width(header); got != m.width-1 {
		t.Errorf("header is %d wide, want %d : the brackets take the place of spaces", got, m.width-1)
	}

	m.status = "Cancelled"
	if got := m.statusLine(); got != "[Cancelled]" {
		t.Errorf("notice = %q, want %q", got, "[Cancelled]")
	}
}

// A notice cut to the width keeps both of its brackets
func TestLongNoticeStaysBracketed(t *testing.T) {
	drawWith(t, termenv.Ascii)
	m := runningModel(t, 30, 10, 1, 0)
	m.status = "Folders stay open while the list is filtered, esc to list all"

	got := m.statusLine()
	if !strings.HasPrefix(got, "[Folders") || !strings.HasSuffix(got, "…]") || lipgloss.Width(got) != m.width {
		t.Errorf("notice = %q, want %d columns, bracketed and cut", got, m.width)
	}
}

// Where Heimdall looks is not what is happening : it stays plain, so that the brackets keep
// meaning something
func TestWhereItLooksIsNotBracketed(t *testing.T) {
	drawWith(t, termenv.Ascii)
	m := runningModel(t, 110, 10, 8, 0)

	if header := m.headerLine(); !strings.HasSuffix(header, "  /work · depth 5") {
		t.Errorf("header %q should end with the plain place it looks in", header)
	}
}

// With colors the background does the work : no bracket
func TestWhatIsFilledIsNotBracketedWithColors(t *testing.T) {
	drawWith(t, termenv.TrueColor)
	m := runningModel(t, 110, 10, 8, 5)
	m.status = "Cancelled"

	drawn := m.headerLine() + m.statusLine()
	for _, bracketed := range []string{"[Heimdall]", "[⟳", "[Cancelled]"} {
		if strings.Contains(drawn, bracketed) {
			t.Errorf("%q should not hold %q", drawn, bracketed)
		}
	}
	if !strings.Contains(drawn, "\x1b[") {
		t.Errorf("%q should be colored", drawn)
	}
}
