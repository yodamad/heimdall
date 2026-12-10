package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/yodamad/heimdall/activity"
)

// The keys the page writes differently from the way bubbletea names them : the arrows are drawn,
// the space bar is named, and = is the unshifted + on most layouts (handleKey takes both)
var helpKeyAliases = map[string]string{
	"up":    "↑",
	"down":  "↓",
	"left":  "←",
	"right": "→",
	" ":     "space",
	"=":     "+",
}

// helpKeyTokens is every key the page names. A cell holds several of them, told apart by a space
// or a slash — except the filter key, which is itself a slash.
func helpKeyTokens() map[string]bool {
	tokens := map[string]bool{}
	for _, g := range helpGroups {
		for _, e := range g.entries {
			for _, word := range strings.Fields(e.keys) {
				if word == "/" {
					tokens[word] = true
					continue
				}
				for _, key := range strings.Split(word, "/") {
					if key != "" {
						tokens[key] = true
					}
				}
			}
		}
	}
	return tokens
}

// listKeyCases reads the keys handleKey answers to in the list, out of the source itself : the
// page and the handler are two hands which have to stay in step, and the only way to know what
// the handler takes is to look at it. The switch wanted is the one on key.String() among the
// statements of handleKey itself — the switch on m.mode has another tag, and the one of the
// details sits inside an if.
func listKeyCases(t *testing.T) []string {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), "app.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "handleKey" || fn.Body == nil {
			continue
		}
		for _, stmt := range fn.Body.List {
			sw, ok := stmt.(*ast.SwitchStmt)
			if !ok || !isKeyStringCall(sw.Tag) {
				continue
			}
			var keys []string
			for _, item := range sw.Body.List {
				clause, ok := item.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, expr := range clause.List {
					lit, ok := expr.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						// Saying nothing here would drop the key from the comparison, which is
						// the one thing this guard must never do quietly
						t.Fatalf("the case %T of handleKey is not a string literal, so this "+
							"guard cannot read the key it answers to", expr)
					}
					key, err := strconv.Unquote(lit.Value)
					if err != nil {
						t.Fatal(err)
					}
					keys = append(keys, key)
				}
			}
			return keys
		}
	}
	t.Fatal("the switch on key.String() of handleKey was not found, so this guard cannot run")
	return nil
}

func isKeyStringCall(tag ast.Expr) bool {
	call, ok := tag.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "String" {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == "key"
}

// TestHelpCoversEveryKeyTheListHandles is the guard against the drift which already happened once :
// the page before this one never said ? opened it, and had lost home and end. It reads both ways,
// as a key named on a page which does nothing misleads just as much as a key nobody is told about.
func TestHelpCoversEveryKeyTheListHandles(t *testing.T) {
	page := helpKeyTokens()

	handled := map[string]bool{}
	for _, key := range listKeyCases(t) {
		token := key
		if alias, ok := helpKeyAliases[key]; ok {
			token = alias
		}
		handled[token] = true
		if !page[token] {
			t.Errorf("the list handles %q, which the help page does not name", key)
		}
	}

	for token := range page {
		if !handled[token] {
			t.Errorf("the help page names %q, which the list does not handle", token)
		}
	}
}

// TestHelpStaysNarrowEnoughForTwoColumns pins the one number the whole layout hangs on. Two
// columns need 2*helpColW + dividerW cells, so one entry allowed to grow wider pushes the page
// out of reach of a 120-column terminal and sends it back to scrolling, where it was before.
func TestHelpStaysNarrowEnoughForTwoColumns(t *testing.T) {
	for _, g := range helpGroups {
		if got := lipgloss.Width(g.heading); got > helpColW {
			t.Errorf("the heading %q is %d cells wide, more than the %d a column takes", g.heading, got, helpColW)
		}
		for _, e := range g.entries {
			if got := lipgloss.Width(e.keys); got > helpKeyW {
				t.Errorf("the keys %q take %d cells, more than the %d of the key column", e.keys, got, helpKeyW)
			}
			if got := helpIndentW + helpKeyW + helpGapW + lipgloss.Width(e.what); got > helpColW {
				t.Errorf("the entry for %q is %d cells wide, more than the %d a column takes", e.keys, got, helpColW)
			}
		}
	}
	if got := helpNaturalW(helpGroups); got > helpColW {
		t.Errorf("the page wants %d cells, more than the %d a column takes", got, helpColW)
	}
}

// TestHelpFitsEverySizeWithoutCuttingALine walks the sizes a terminal really comes in, in pane
// cells : a width of width-2 and a height of height-5, which is what layout hands the pane. Each
// one says which rung of the ladder it has to land on, so that a layout change which quietly
// stops using the second column, or starts scrolling where it used to fit, is a failure here.
func TestHelpFitsEverySizeWithoutCuttingALine(t *testing.T) {
	keepTheme(t)
	useProfile(t, termenv.TrueColor)

	for _, tc := range []struct {
		name          string
		width, height int
		fits          bool
		twoColumns    bool
		roomy         bool
		wraps         bool
	}{
		{"a tall wide terminal", 158, 45, true, false, true, false},
		{"room for two roomy columns", 118, 25, true, true, true, false},
		{"a wide terminal of 24 rows", 118, 19, true, true, false, false},
		// The threshold itself : two columns need the page twice over, plus the divider
		{"one cell short of two columns", 112, 19, false, false, false, false},
		{"exactly two columns wide", 113, 19, true, true, false, false},
		// And the height at which the densest rung stops fitting
		{"a pane of exactly two tight columns", 118, 18, true, true, false, false},
		{"a line short of two tight columns", 118, 17, false, true, false, false},
		{"the 80x24 terminal everyone has", 78, 19, false, false, false, false},
		{"a short and narrow terminal", 58, 15, false, false, false, false},
		{"narrow enough to wrap", 38, 7, false, false, false, true},
		{"wide and almost flat", 198, 3, false, true, false, false},
		{"the shortest pane there is", 78, 3, false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := helpLines(helpGroups, tc.width, tc.height)
			if len(lines) == 0 {
				t.Fatal("the page came out empty")
			}

			blank, twoHeadings := false, false
			for i, line := range lines {
				if got := lipgloss.Width(line); got != tc.width {
					t.Errorf("line %d is %d cells wide, want %d : %q", i, got, tc.width, stripAnsi(line))
				}
				if strings.Contains(line, "…") {
					t.Errorf("line %d was cut short : %q", i, stripAnsi(line))
				}
				// A blank line still carries the divider when there are two columns
				if strings.TrimSpace(strings.ReplaceAll(stripAnsi(line), "│", "")) == "" {
					blank = true
				}
				if headingsOn(line) > 1 {
					twoHeadings = true
				}
			}

			if got := len(lines) <= tc.height; got != tc.fits {
				t.Errorf("the page takes %d lines of the %d of the pane, fits=%v, want %v",
					len(lines), tc.height, got, tc.fits)
			}
			if twoHeadings != tc.twoColumns {
				t.Errorf("two columns = %v, want %v", twoHeadings, tc.twoColumns)
			}
			if blank != tc.roomy {
				t.Errorf("blank lines between the groups = %v, want %v", blank, tc.roomy)
			}

			// Whatever the rung, nothing is lost on the way : wrapping and the second column move
			// lines about, they never drop a line. The keys are looked for in the key column, with
			// the indent of a line in front of them, as a bare "a" or "r" is found in the prose of
			// any description.
			page := stripAnsi(strings.Join(lines, "\n"))
			for _, g := range helpGroups {
				if !tc.wraps && !strings.Contains(page, g.heading) {
					t.Errorf("the heading %q is not on the page", g.heading)
				}
				for _, e := range g.entries {
					if cell := "  " + e.keys + " "; !strings.Contains(page, cell) {
						t.Errorf("%q is not in the key column of the page", e.keys)
					}
					// A description is only on the page whole where the column holds it
					if !tc.wraps && !strings.Contains(page, e.what) {
						t.Errorf("what %q does, %q, is not on the page", e.keys, e.what)
					}
				}
			}
		})
	}
}

// TestHelpCutsRatherThanWrapsIntoANarrowColumn is the floor of the layout. Wrapping a description
// into a column of six or eleven cells put one or two words on each line and had fit ellipsise
// most of them : at 27 cells that was a page of 81 lines saying less than the 32 it says when each
// line is cut once instead. The page may still grow by a wrapped heading, never by a split
// description.
func TestHelpCutsRatherThanWrapsIntoANarrowColumn(t *testing.T) {
	keepTheme(t)
	useProfile(t, termenv.TrueColor)

	// Widths which leave the descriptions less than helpWrapW cells, once the key column and its
	// margins are taken off the front of the line
	for _, width := range []int{18, 22, 27, 35} {
		lines := helpLines(helpGroups, width, 10)

		if most := helpHeight(helpGroups, false) + 2*len(helpGroups); len(lines) > most {
			t.Errorf("width %d: the page takes %d lines, more than the %d a cut page can",
				width, len(lines), most)
		}
		for i, line := range lines {
			if strings.TrimSpace(stripAnsi(line)) == "…" {
				t.Errorf("width %d: line %d says nothing but that it was cut", width, i)
			}
		}
		// Cut or not, every key is still named in the key column
		page := stripAnsi(strings.Join(lines, "\n"))
		for _, g := range helpGroups {
			for _, e := range g.entries {
				if cell := "  " + e.keys + " "; !strings.Contains(page, cell) {
					t.Errorf("width %d: %q is not in the key column", width, e.keys)
				}
			}
		}
	}
}

// headingsOn counts the headings a single line holds, which is how the second column is told from
// the first : two headings side by side can only be two columns
func headingsOn(line string) int {
	nb := 0
	for _, g := range helpGroups {
		if strings.Contains(stripAnsi(line), g.heading) {
			nb++
		}
	}
	return nb
}

// TestHelpScrollsOnlyWhenTheDensestLayoutOverflows is the promise the design rests on : scrolling
// is the floor, not the first answer, so on a terminal where the page fits nothing changes and any
// key still goes back.
func TestHelpScrollsOnlyWhenTheDensestLayoutOverflows(t *testing.T) {
	t.Run("a terminal it fits on", func(t *testing.T) {
		m := quiet(t, 160, 50)
		press(m, "?")

		if m.mode != modeHelp {
			t.Fatalf("? should open the help, mode is %v", m.mode)
		}
		if m.helpScrolls() {
			t.Error("the page fits on a 160x50 terminal, it should not scroll")
		}
		if keys := stripAnsi(m.keysLine()); !strings.Contains(keys, "any key go back") {
			t.Errorf("the keys line should say any key goes back : %q", keys)
		}
		// A key which scrolls a page too long for its pane closes this one, as every other does
		press(m, "j")
		if m.mode != modeList {
			t.Error("any key should go back from a help page which fits")
		}
	})

	t.Run("a terminal it does not fit on", func(t *testing.T) {
		m := quiet(t, 80, 5)
		press(m, "?")

		if !m.helpScrolls() {
			t.Fatal("the page cannot fit a pane of 3 lines, it should scroll")
		}
		keys := stripAnsi(m.keysLine())
		if !strings.Contains(keys, "scroll") || !strings.Contains(keys, "esc go back") {
			t.Errorf("the keys line should say what scrolls and what goes back : %q", keys)
		}
		// Ten keys scroll this page, so a line offering any other key as the way out would send
		// a reader pressing g or j nowhere
		if strings.Contains(keys, "any key") || strings.Contains(keys, "any other key") {
			t.Errorf("the keys line promises more than the page takes : %q", keys)
		}

		press(m, "j")
		if m.mode != modeHelp {
			t.Fatal("j should scroll the help, not close it")
		}
		if m.helpView.YOffset == 0 {
			t.Error("j should have scrolled the page down a line")
		}

		press(m, "G")
		if !m.helpView.AtBottom() {
			t.Error("G should reach the end of the page")
		}
		// What the whole feature is for : the last group can be read on a terminal of 5 rows
		last := helpGroups[len(helpGroups)-1].heading
		if view := stripAnsi(m.View()); !strings.Contains(view, last) {
			t.Errorf("the end of the page should show %q, got :\n%s", last, view)
		}

		press(m, "g")
		if !m.helpView.AtTop() {
			t.Error("g should go back to the top of the page")
		}

	})
}

// TestEveryKeyThePageIsScrolledWith walks the keys handleHelpKey answers to, each by the message a
// terminal really sends for it. The page is scrolled with the keys the list is read with, so all of
// them have to work, not only the two the keys line has room to name.
func TestEveryKeyThePageIsScrolledWith(t *testing.T) {
	for _, tc := range []struct {
		name string
		msg  tea.KeyMsg
		down bool
	}{
		{"down", tea.KeyMsg{Type: tea.KeyDown}, true},
		{"j", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}, true},
		{"pgdown", tea.KeyMsg{Type: tea.KeyPgDown}, true},
		{"end", tea.KeyMsg{Type: tea.KeyEnd}, true},
		{"G", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("G")}, true},
		{"up", tea.KeyMsg{Type: tea.KeyUp}, false},
		{"k", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}, false},
		{"pgup", tea.KeyMsg{Type: tea.KeyPgUp}, false},
		{"home", tea.KeyMsg{Type: tea.KeyHome}, false},
		{"g", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("g")}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := quiet(t, 80, 24)
			press(m, "?")
			if !m.helpScrolls() {
				t.Fatal("this size is meant to make the page scroll")
			}
			// A key which goes up is tried from the bottom, where it has somewhere to go
			if !tc.down {
				m.helpView.GotoBottom()
			}
			before := m.helpView.YOffset

			m.Update(tc.msg)

			if m.mode != modeHelp {
				t.Fatalf("%s should scroll the page, not close it", tc.name)
			}
			switch {
			case tc.down && m.helpView.YOffset <= before:
				t.Errorf("%s left the page at line %d, it should have gone down from %d",
					tc.name, m.helpView.YOffset, before)
			case !tc.down && m.helpView.YOffset >= before:
				t.Errorf("%s left the page at line %d, it should have gone up from %d",
					tc.name, m.helpView.YOffset, before)
			}
		})
	}
}

// TestASizeItAlreadyHasLeavesThePageWhereItIs : a terminal says its size again on things which did
// not change it, a tmux detach and re-attach for one. Laying the page out again on those would take
// a reader halfway down it back to the top.
func TestASizeItAlreadyHasLeavesThePageWhereItIs(t *testing.T) {
	m := quiet(t, 80, 24)
	press(m, "?")
	press(m, "G")
	if !m.helpScrolls() || m.helpView.AtTop() {
		t.Fatal("this size should scroll, and G should have left the top")
	}
	offset := m.helpView.YOffset

	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	if m.helpView.YOffset != offset {
		t.Errorf("the page went from line %d to line %d on a resize which changed nothing",
			offset, m.helpView.YOffset)
	}
}

// unsized is a model which has not been told the size of its terminal yet, which is what one is
// between its first key and the first WindowSizeMsg
func unsized(t *testing.T) *model {
	t.Helper()
	m := newModel(t.TempDir()+"/", 3)
	m.log = activity.New(activity.DefaultCapacity)
	m.discovering = false
	return m
}

// TestHelpOnATerminalWhichHasNotSaidItsSizeYet : the pane has no width to lay a page out for, and
// the page of the width before would be wider than the frame, which is the one thing paintSurface
// cannot keep whole
func TestHelpOnATerminalWhichHasNotSaidItsSizeYet(t *testing.T) {
	m := unsized(t)
	press(m, "?")

	if m.mode != modeHelp {
		t.Fatalf("? should open the help, mode is %v", m.mode)
	}
	if got := m.View(); got != "" {
		t.Errorf("nothing can be drawn before the size is known, got %q", got)
	}
	if got := stripAnsi(m.helpView.View()); strings.TrimSpace(got) != "" {
		t.Errorf("the pane should hold no page while it has no width, got %q", got)
	}

	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	if view := stripAnsi(m.View()); !strings.Contains(view, helpGroups[0].heading) {
		t.Errorf("the page should be laid out once the size is known, got :\n%s", view)
	}
}

// TestTheViewportKeysDoNotSwallowTheWayOut guards the reason the key is never handed to the
// viewport : its default keymap takes space, f, b, u and d, and a reader pressing one of those to
// leave a page which scrolls would get a page down instead of their list back.
func TestTheViewportKeysDoNotSwallowTheWayOut(t *testing.T) {
	for _, key := range []string{" ", "f", "b", "u", "d", "esc", "q", "?"} {
		t.Run(strings.TrimSpace("key "+key), func(t *testing.T) {
			m := quiet(t, 80, 5)
			press(m, "?")
			if !m.helpScrolls() {
				t.Fatal("this size is meant to make the page scroll")
			}

			press(m, key)
			if m.mode != modeList {
				t.Errorf("%q should have gone back to the list, mode is %v", key, m.mode)
			}
		})
	}
}

// TestHelpOpensAtTheTopAndAResizeTakesItBack : a page laid out again is a different page, as one
// column can have become two, so an offset kept from before would point nowhere. SetContent
// clamps a stale offset to the bottom, which is the one place a reader opening the help does not
// want to land.
func TestHelpOpensAtTheTopAndAResizeTakesItBack(t *testing.T) {
	m := quiet(t, 80, 5)
	press(m, "?")
	press(m, "G")
	if m.helpView.AtTop() {
		t.Fatal("G should have scrolled away from the top")
	}

	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	if !m.helpView.AtTop() {
		t.Error("a resize lays the page out again, which puts it back at its top")
	}

	press(m, "G")
	press(m, "esc")
	press(m, "?")
	if !m.helpView.AtTop() {
		t.Error("the help should open at its top, wherever it was left")
	}
}
