package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// The help page is the keys, grouped by what one is trying to do, and nothing else : what the keys
// then do is written down in the docsite, which has the room for it. The page used to carry three
// paragraphs of prose and ran 54 lines, which the pane cut off without a word on any terminal
// shorter than 51 rows : a help page which cannot be read to the end is the defect this replaces.
//
// Two columns are what make it fit. The page is laid out in the densest form which fits the pane,
// from one roomy column down to two tight ones, and only when even that overflows does the pane
// scroll. Scrolling is the floor rather than the first answer because "any key goes back" then
// stays true everywhere the page fits, which is most terminals, and a reader who cannot see the
// whole page is told which keys scroll it instead of being left to guess that there is more.

// helpEntry is one line of the page : the keys which do something, and what they do
type helpEntry struct {
	keys string
	what string
}

// helpGroup is the keys of one task, under the heading naming it
type helpGroup struct {
	heading string
	entries []helpEntry
}

const (
	// Width of the key column, set by its widest cell, "g/G home/end"
	helpKeyW = 12
	// The margins of the key column : the indent of a line, and the gap before the description
	helpIndentW = 2
	helpGapW    = 2
	// What one column of the page is allowed to take. Two columns need 2*helpColW + dividerW, so
	// a single entry grown past it puts the two-column page out of reach of a 120-column terminal
	// and sends that terminal back to scrolling : a test pins every entry to this width.
	helpColW = 56
	// The narrowest column still worth wrapping into. Under it a wrapped text comes out one or
	// two words to the line, and fit then ellipsises most of them : at 27 cells that was a page of
	// 81 lines saying less than the 32 it says when each line is simply cut once.
	helpWrapW = 20
)

// helpGroups is the page itself, in the order one reaches for the keys : how to get out and how to
// get help first, then moving about, narrowing the list, choosing repositories and acting on them,
// and last the screens which say their own keys once they are open.
var helpGroups = []helpGroup{{
	heading: "Heimdall",
	entries: []helpEntry{
		{"?", "this help"},
		{"t", "switch to the other theme"},
		{"q", "quit"},
	},
}, {
	heading: "Move",
	entries: []helpEntry{
		{"↑/↓ j/k", "move"},
		{"g/G home/end", "first / last repository"},
		{"pgup/pgdown", "previous / next page"},
		{"enter", "collapse / expand the folder"},
		{"← h", "collapse the folder, or go up to it"},
		{"→ l", "expand the folder, or go into it"},
		{"z", "collapse / expand all the folders"},
		{"tab", "the details, tab or esc to come back"},
	},
}, {
	heading: "Narrow the list",
	entries: []helpEntry{
		{"/", "filter repositories by path"},
		{"esc", "clear the filter, then the selection"},
		{"d", "look in another folder"},
		{"+/-", "look one level deeper / less deep"},
	},
}, {
	heading: "Select / unselect",
	entries: []helpEntry{
		{"space", "the repository, or the whole folder"},
		{"a", "all the listed repositories"},
		{"u", "the ones which can be pulled"},
	},
}, {
	heading: "Act on the selection, else on the line under the cursor",
	entries: []helpEntry{
		{"r", "read local status again"},
		{"f", "fetch"},
		{"p", "pull, skipped on local changes"},
		{"w", "remove the unused worktrees"},
		{"m", "run the morning routine"},
		{"!", "run a command"},
	},
}, {
	heading: "Other screens, each says its own keys at the bottom",
	entries: []helpEntry{
		{"L", "what Heimdall is doing"},
		{"c", "check and update the credentials"},
	},
}}

// helpLines lays the page out for a pane of width cells and height lines. It returns the roomiest
// form which fits and, when none does, the densest the width allows : more lines than height is
// how the caller is told to scroll. Every line is exactly width cells, and no line is dropped, so
// every key can be read whatever the terminal : a page too long for its pane is scrolled, never
// cut. Only a column narrower than helpWrapW has its lines cut, one each, see helpWrap.
func helpLines(groups []helpGroup, width, height int) []string {
	if width <= 0 {
		return []string{""}
	}

	// A column narrower than the page wants wraps descriptions, which costs more lines than the
	// second column saves : two columns are only laid out when both are wide enough to hold it.
	// The rungs are tried roomiest first, so a page which fits twice over is shown the roomier way.
	natural := helpNaturalW(groups)
	type rung struct{ roomy, two bool }
	ladder := []rung{{true, false}, {false, false}}
	if width >= 2*natural+dividerW {
		ladder = append(ladder, rung{true, true}, rung{false, true})
	}

	var lines []string
	for _, r := range ladder {
		lines = helpPage(groups, width, r.roomy, r.two)
		if len(lines) <= height {
			return lines
		}
	}
	// Nothing fits : the last rung tried is the densest this width allows, and the pane scrolls it
	return lines
}

// helpNaturalW is the width the page would like : its widest heading, or its widest entry, so that
// nothing has to be wrapped
func helpNaturalW(groups []helpGroup) int {
	w := 0
	for _, g := range groups {
		w = max(w, lipgloss.Width(g.heading))
		for _, e := range g.entries {
			w = max(w, helpIndentW+helpKeyW+helpGapW+lipgloss.Width(e.what))
		}
	}
	return w
}

// helpPage renders the whole page, in one or two columns, with or without the blank lines between
// the groups. Every line it returns is exactly width cells.
func helpPage(groups []helpGroup, width int, roomy, two bool) []string {
	if !two {
		rows := helpRows(groups, roomy, width)
		lines := make([]string, 0, len(rows))
		for _, r := range rows {
			lines = append(lines, helpRender(r, width))
		}
		return lines
	}

	// The two columns are joined by hand, with the divider of the list and the details, so that
	// the page reads like the rest of the screen
	leftW := (width - dividerW) / 2
	rightW := width - leftW - dividerW
	cut := helpSplit(groups, roomy)
	left := helpRows(groups[:cut], roomy, leftW)
	right := helpRows(groups[cut:], roomy, rightW)
	divider := dimStyle.Render(dividerGlyph)

	lines := make([]string, 0, max(len(left), len(right)))
	for i := range max(len(left), len(right)) {
		line := strings.Repeat(" ", leftW)
		if i < len(left) {
			line = helpRender(left[i], leftW)
		}
		if i < len(right) {
			line += divider + helpRender(right[i], rightW)
		} else {
			// Past the end of the right column the divider would rule a line under nothing
			line += strings.Repeat(" ", width-leftW)
		}
		lines = append(lines, line)
	}
	return lines
}

// helpSplit is where the groups are cut in two, at the boundary leaving the columns as even as it
// can. A group is never split : a heading in one column with its keys in the other reads worse
// than a page which scrolls.
func helpSplit(groups []helpGroup, roomy bool) int {
	best, bestTallest := 1, 0
	for cut := 1; cut < len(groups); cut++ {
		tallest := max(helpHeight(groups[:cut], roomy), helpHeight(groups[cut:], roomy))
		if bestTallest == 0 || tallest < bestTallest {
			best, bestTallest = cut, tallest
		}
	}
	return best
}

// helpHeight is the lines a column of groups takes. It counts nothing for wrapping, which is why
// it is only ever asked about a two-column page : there the columns are at least as wide as the
// page wants, so no line is ever wrapped.
func helpHeight(groups []helpGroup, roomy bool) int {
	h := 0
	for i, g := range groups {
		if roomy && i > 0 {
			h++
		}
		h += 1 + len(g.entries)
	}
	return h
}

// helpRow is one line of the page before it is painted. A styled line can be neither padded nor
// cut without eating half an escape sequence, so the text is kept plain until the last moment.
type helpRow struct {
	text    string
	heading bool
}

// helpRows renders the groups as plain lines no wider than w, wrapping a heading or a description
// which does not fit rather than cutting it. Wrapping only ever happens in one column, as a
// two-column page is laid out only when both columns hold the page at its own width.
func helpRows(groups []helpGroup, roomy bool, w int) []helpRow {
	indent := helpIndentW + helpKeyW + helpGapW
	var rows []helpRow
	for i, g := range groups {
		if roomy && i > 0 {
			rows = append(rows, helpRow{})
		}
		for _, line := range helpWrap(g.heading, w) {
			rows = append(rows, helpRow{text: line, heading: true})
		}
		for _, e := range g.entries {
			keys := strings.Repeat(" ", helpIndentW) + fit(e.keys, helpKeyW) + strings.Repeat(" ", helpGapW)
			for j, line := range helpWrap(e.what, w-indent) {
				if j == 0 {
					rows = append(rows, helpRow{text: keys + line})
					continue
				}
				// What had to be wrapped is kept under itself, clear of the key column
				rows = append(rows, helpRow{text: strings.Repeat(" ", indent) + line})
			}
		}
	}
	return rows
}

// helpWrap breaks text into lines of at most w cells, on word boundaries. A column narrower than
// helpWrapW is handed the text whole instead, for fit to cut once : see helpWrapW for why a page
// of cut lines beats a page of wrapped ones down there.
func helpWrap(text string, w int) []string {
	if w < helpWrapW || lipgloss.Width(text) <= w {
		return []string{text}
	}

	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		switch {
		case line == "":
			line = word
		case lipgloss.Width(line)+1+lipgloss.Width(word) <= w:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		// Text made of nothing but spaces has no word to keep, and a row has to be returned all
		// the same : dropping it would take the key it belongs to off the page
		return []string{text}
	}
	return lines
}

// helpRender fills a row to exactly w cells, and paints a heading once the line is whole : fit
// slices runes, so it has to be given plain text
func helpRender(r helpRow, w int) string {
	if r.heading {
		return boldStyle.Render(fit(r.text, w))
	}
	return fit(r.text, w)
}

// openHelp shows the help page, at its top. The theme is not followed here the way the activity
// pane is in switchTheme : the page is laid out again at every open, and t closes the help rather
// than switching behind it, so what is on screen is always in the colors in force.
func (m *model) openHelp() tea.Cmd {
	m.mode = modeHelp
	m.syncHelpView()
	return nil
}

// syncHelpView lays the page out for the pane it has, and goes back to its top. Unlike
// syncLogView, which keeps its offset and follows the last lines, a page laid out again is a
// different page : a resize can turn one column into two, so an offset kept from before points
// nowhere, and SetContent clamps a stale offset to the bottom, which is the one place a reader
// opening the help does not want to land.
func (m *model) syncHelpView() {
	if m.helpView.Width <= 0 {
		// Nothing can be laid out, and the page laid out for the width before would be wider than
		// the pane : lines wider than the frame are what paintSurface cannot keep whole
		m.helpView.SetContent("")
		return
	}
	page := helpLines(helpGroups, m.helpView.Width, m.helpView.Height)
	m.helpView.SetContent(strings.Join(page, "\n"))
	m.helpView.GotoTop()
}

// helpScrolls says whether the page is longer than the pane showing it, which happens only on a
// terminal too short for even two tight columns. The keys and the line saying what they do both
// ask it, so the two cannot disagree.
func (m *model) helpScrolls() bool {
	return m.helpView.TotalLineCount() > m.helpView.Height
}

// handleHelpKey scrolls the page when it does not fit, and closes on any key when it does. The
// scroll keys are the ones the list is read with, so the page is read the way it teaches.
//
// The key is never handed to the viewport, as the activity pane does with its own : the default
// keymap of a viewport takes space, f, b, u, d and ctrl+u/ctrl+d, and each of those is a key a
// reader may well press to leave. Closing on everything which is not a scroll key is decided here,
// from the one list the keys line also reads.
func (m *model) handleHelpKey(key tea.KeyMsg) tea.Cmd {
	if !m.helpScrolls() {
		m.mode = modeList
		return nil
	}

	switch key.String() {
	case "up", "k":
		m.helpView.LineUp(1)
	case "down", "j":
		m.helpView.LineDown(1)
	case "pgup":
		m.helpView.ViewUp()
	case "pgdown":
		m.helpView.ViewDown()
	case "home", "g":
		m.helpView.GotoTop()
	case "end", "G":
		m.helpView.GotoBottom()
	default:
		m.mode = modeList
	}
	return nil
}
