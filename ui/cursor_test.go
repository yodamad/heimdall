package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/yodamad/heimdall/creds"
	"github.com/yodamad/heimdall/entity"
)

// useProfile sets the color profile of a test, and gives the previous one back after it.
// It is set rather than left to be detected : CLICOLOR_FORCE colors even a test run.
func useProfile(t *testing.T, profile termenv.Profile) {
	t.Helper()
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(profile)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
}

func cursorModel() *model {
	m := newModel("/work", 5)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m.Update(discoveredMsg{paths: []string{
		filepath.Join("/work", "clients", "api"),
		filepath.Join("/work", "clients", "web"),
	}})
	return m
}

// cursorLines draws every kind of line a cursor can be on, with the cursor and without
func cursorLines(m *model) map[string]func(isCursor bool) string {
	repository := m.current()
	branch := func(b entity.Branch) func(bool) string {
		return func(isCursor bool) string { return m.branchLine(b, isCursor) }
	}
	return map[string]func(bool) string{
		"folder":         func(isCursor bool) string { return m.folderLine(m.lines[0], isCursor) },
		"repository":     func(isCursor bool) string { return m.rowLine(repository, 1, isCursor) },
		"current branch": branch(entity.Branch{Name: "main", Current: true, Upstream: "origin/main"}),
		"other branch":   branch(entity.Branch{Name: "dev", Upstream: "origin/dev"}),
		"credential": func(isCursor bool) string {
			m.credCursor = 1
			if isCursor {
				m.credCursor = 0
			}
			return m.credLine(0, creds.Result{Host: "github.test"})
		},
	}
}

// Nothing can be colored, bold nor reversed in the Ascii profile : only a character says
// where the cursor is. It is not asked for by --no-color alone, NO_COLOR and TERM=dumb lead
// there too, so the flag stays unset here.
func TestCursorIsMarkedWhenNothingCanBeColored(t *testing.T) {
	useProfile(t, termenv.Ascii)

	for kind, draw := range cursorLines(cursorModel()) {
		on, off := draw(true), draw(false)
		if !strings.HasPrefix(on, ">") || !strings.HasPrefix(off, " ") {
			t.Errorf("%s : only the cursor line should start with > :\n%q\n%q", kind, on, off)
			continue
		}
		// The line of a credential is only fitted to the screen under the cursor
		if strings.TrimRight(on[1:], " ") != strings.TrimRight(off[1:], " ") {
			t.Errorf("%s : the marker should move nothing :\n%q\n%q", kind, on, off)
		}
	}
}

// The star of the branch the repository is on gives the first column to the cursor, and
// stays where it is whether the cursor is on its line or not
func TestCursorAndCurrentBranchStarAreBothShown(t *testing.T) {
	useProfile(t, termenv.Ascii)
	draw := cursorLines(cursorModel())["current branch"]

	on, off := draw(true), draw(false)
	if !strings.HasPrefix(on, ">*main ") || !strings.HasPrefix(off, " *main ") {
		t.Errorf("both the cursor and the star should be shown, the star not moving :\n%q\n%q", on, off)
	}
}

// The screen around the list must not eat the column the cursor is told by
func TestCursorMarkerReachesTheScreen(t *testing.T) {
	useProfile(t, termenv.Ascii)
	m := cursorModel()

	view := m.View()
	var marked []string
	for _, line := range strings.Split(view, "\n") {
		if strings.HasPrefix(line, ">") {
			marked = append(marked, line)
		}
	}
	if len(marked) != 1 || !strings.Contains(marked[0], m.current().base) {
		t.Errorf("the line of the repository under the cursor should be the only one marked :\n%s", view)
	}
}

// With colors, the band behind the line is enough : no marker is added to it
func TestCursorIsABandWithColors(t *testing.T) {
	useProfile(t, termenv.TrueColor)

	for kind, draw := range cursorLines(cursorModel()) {
		on, off := draw(true), draw(false)
		if !strings.Contains(on, "48;2;") || strings.Contains(off, "48;2;") {
			t.Errorf("%s : only the cursor line should have a background :\n%q\n%q", kind, on, off)
		}
		if strings.HasPrefix(stripAnsi(on), ">") {
			t.Errorf("%s : the marker is only for when nothing can be colored :\n%q", kind, on)
		}
	}
}

// With colors the first column is not needed by the cursor : the star stays in it, as git does
func TestCurrentBranchStarComesFirstWithColors(t *testing.T) {
	useProfile(t, termenv.TrueColor)
	draw := cursorLines(cursorModel())["current branch"]

	for _, isCursor := range []bool{true, false} {
		if line := stripAnsi(draw(isCursor)); !strings.HasPrefix(line, "* main ") {
			t.Errorf("the star should be in the first column, cursor %v :\n%q", isCursor, line)
		}
	}
}
