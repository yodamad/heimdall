package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/yodamad/heimdall/commons"
	"github.com/yodamad/heimdall/entity"
)

// bandPaint hands back how the spans of one row are written, banded when the row is the one under
// the cursor. The band is laid on every span and never on the composed line : a style wrapping a
// line which already holds spans ends at its first inner reset, and painting puts the surface back
// there, so a wrapped band shows as a stripe over the first span and nothing else.
//
// Every row builder takes its paint from here rather than closing over the rule itself, so that
// one of them cannot quietly lose a case the others have : where there is no color to lay a band
// in, the row is meant to be reversed instead. Meant to be, because the profile which drops the
// color drops the reverse with it, so that arm paints nothing as things stand. Pre-existing.
func bandPaint(isCursor bool) func(lipgloss.Style, string) string {
	return func(style lipgloss.Style, text string) string {
		if isCursor && commons.NoColor {
			style = style.Reverse(true)
		} else if isCursor {
			style = style.Background(cursorColor)
		}
		return style.Render(text)
	}
}

// state of a repository, ordered from the most to the least urgent
type state int

const (
	stateBroken state = iota // error, or diverged from origin
	stateBehind
	stateDirty
	stateAhead
	stateClean
	stateLoading
)

// A fetch older than this is not trusted anymore
const staleAfter = 24 * time.Hour

// Every color of the TUI is an AdaptiveColor : lipgloss picks its Light or its Dark side at every
// render, from a flag of the renderer which theme.go pins once at startup. So the theme is
// switched by setting that flag, and the next render repaints the screen : no style is built per
// theme, and nothing here is read twice. A pair always keeps one hue, so that the color table of
// the documentation stays true on both themes : what is bright on the dark surface is the same
// color, darkened, on the light one. Anything added here needs both sides filled in, as a missing
// one is neither a compile error nor a failing test, only a color missing on one theme.
//
// Heimdall paints its own surface, see surface.go, so every value below is read against
// surfaceColor and against cursorColor, never against the background of the terminal. That is
// what makes a theme a theme : the light one is light on any terminal. Every ink clears 4.5:1 on
// both, except the two which are drawn bold on the cursor band, where the floor for bold text is
// 3:1. The inks also stay at least 22 apart in dE76, so they are told apart and not only read.

// The surface Heimdall draws on, and the whole reason the themes are themes : the light side is a
// pale cold sky, the dark side the night it was already tuned for. Painted by surface.go only.
var surfaceColor = lipgloss.AdaptiveColor{Light: "#EAEFF5", Dark: "#10141C"}

// The ink of everything which carries no color of its own, which is most of what is written : the
// repository names, the branches, the commit subjects, the headings. It is stated with the
// surface and never apart from it, see surface.go for why the two are a pair. It reads at 13.5:1
// on the surface and 11.4:1 on the cursor band, on both themes.
var textColor = lipgloss.AdaptiveColor{Light: "#1B2430", Dark: "#D7DEE8"}

// What is secondary, or not known yet. The dark side is lifted from the #6E7B8B it used to be,
// which read at 4.28:1 on the surface and so was under the bar the rest of the palette holds.
var dimColor = lipgloss.AdaptiveColor{Light: "#59626E", Dark: "#7F8B99"}

// The state colors, from warm to cold as urgency decreases. They are used for the state only.
// Typed as AdaptiveColor rather than as the TerminalColor interface, so that a color with a dark
// side only cannot be slipped in where these flow.
//
// The dark sides are the ones Heimdall has always had. The light sides are darkened for the light
// surface, which is a shade below white : the values tuned against white itself sat just under
// 4.5:1 once the surface was painted under them.
var stateColors = map[state]lipgloss.AdaptiveColor{
	stateBroken:  {Light: "#B3261E", Dark: "#E5484D"},
	stateBehind:  {Light: "#A64A08", Dark: "#F5A524"},
	stateDirty:   {Light: "#6F6100", Dark: "#E9D66B"},
	stateAhead:   {Light: "#0E6D65", Dark: "#5BC8AF"},
	stateClean:   {Light: "#296E2C", Dark: "#6BBF59"},
	stateLoading: dimColor,
}

// The two states drawn bold. Urgency is carried by weight and not by a brighter color : a
// saturated red cannot be made as luminous as a pale yellow without turning pink, so pushing the
// contrast of what matters most is what washes it out. Bold also lowers the floor these two have
// to clear on the cursor band to 3:1, which is what lets stateBroken keep its own red.
var boldStates = map[state]bool{stateBroken: true, stateBehind: true}

// stateStyle is how a state is written: in its own color, and bold when it is one of the two
// which are urgent. Everything naming a state in words goes through this, so that the weight
// cannot be given to one of them and forgotten on another.
func stateStyle(st state) lipgloss.Style {
	style := lipgloss.NewStyle().Foreground(stateColors[st])
	if boldStates[st] {
		style = style.Bold(true)
	}
	return style
}

var stateNames = map[state]string{
	stateBroken:  "in trouble",
	stateBehind:  "behind",
	stateDirty:   "changed",
	stateAhead:   "not pushed",
	stateClean:   "up to date",
	stateLoading: "being read",
}

var (
	dimStyle  = lipgloss.NewStyle().Foreground(dimColor)
	okStyle   = lipgloss.NewStyle().Foreground(stateColors[stateAhead])
	koStyle   = lipgloss.NewStyle().Foreground(stateColors[stateBroken])
	warnStyle = lipgloss.NewStyle().Foreground(stateColors[stateBehind])
	boldStyle = lipgloss.NewStyle().Bold(true)
	// What is happening right now must be read at a glance: a badge in the header,
	// a bright line for a row being worked on, and a filled bar for a notice
	activityStyle = lipgloss.NewStyle().Bold(true).Foreground(onFillColor).Background(stateColors[stateBehind])
	busyStyle     = lipgloss.NewStyle().Bold(true).Foreground(flightColor)
	noticeStyle   = lipgloss.NewStyle().Bold(true).Foreground(onFillColor).Background(stateColors[stateBehind])
	selectColor   = lipgloss.AdaptiveColor{Light: "#2D5AC6", Dark: "#9DB8FF"}
	// The band the cursor is drawn on : it sinks on the light surface and lifts on the dark one,
	// both meaning "this row is the one". It is as far from the surface as it can go and still
	// leave every ink readable on top of it, which is not very far : stateBroken reads at 4.71:1
	// on the surface, so it is the red which caps the band, and pushing the band further would
	// mean giving that red up. It is 1.18:1 from the surface on the dark theme and 1.19:1 on the
	// light one. A left edge mark in selectColor would carry the row better than the band does,
	// but it costs a column in three different row builders, so it is left out of this change.
	cursorColor = lipgloss.AdaptiveColor{Light: "#D3DDE9", Dark: "#1C2430"}
	// What is written on a filled badge or bar. It is the surface itself, so a filled element
	// reads as a hole cut in the sky rather than a sticker laid on it. Named for the fill and not
	// for the ink, as textColor is the ink : one of the two is the wrong answer everywhere the
	// other is right, and they are each other's opposite.
	onFillColor = surfaceColor
	// The meter of the run panel is read as the band under the header : what is done in the color
	// of a repository needing nothing, what is in flight in the color of a repository worked on,
	// and what is left in the quiet track the cursor is drawn on
	flightColor = selectColor
	trackColor  = cursorColor
)

// asciiProfile says that nothing can be colored, bold nor reversed : every attribute is
// dropped, not only the colors. --no-color asks for it, but NO_COLOR, CLICOLOR=0 and a
// terminal known for no color, TERM=dumb or plain xterm, lead there as well, which is why
// the profile is asked and not the flag.
func asciiProfile() bool {
	return lipgloss.ColorProfile() == termenv.Ascii
}

// segment is a part of a line of a list, with the style it is drawn with
type segment struct {
	style lipgloss.Style
	text  string
}

// paintLine draws a line a cursor can be on, the same way for every list : a band behind it,
// or, when there is no way to draw one, a > in its first column. Reverse video is no fallback,
// it is an attribute and goes with the colors ; a character is all that is left. The > takes
// the place of a space rather than being added, so that no column moves with the cursor :
// every line given here keeps its first one blank in the Ascii profile.
func paintLine(isCursor bool, segments ...segment) string {
	var b strings.Builder
	for _, s := range segments {
		if isCursor {
			s.style = s.style.Background(cursorColor)
		}
		b.WriteString(s.style.Render(s.text))
	}
	line := b.String()
	if isCursor && asciiProfile() {
		if rest, blank := strings.CutPrefix(line, " "); blank {
			return ">" + rest
		}
	}
	return line
}

func behind(gf entity.GitFolder) int {
	nb, _ := strconv.Atoi(strings.TrimSpace(gf.RemoteChanges))
	return nb
}

func stateOf(r *row) state {
	switch {
	case !r.loaded:
		return stateLoading
	case r.gf.Err != "", behind(r.gf) > 0 && r.gf.Ahead > 0:
		return stateBroken
	case behind(r.gf) > 0:
		return stateBehind
	case r.gf.HasLocalChanges:
		return stateDirty
	case r.gf.Ahead > 0:
		return stateAhead
	}
	return stateClean
}

// stale repositories have not been fetched recently, their remote changes may be outdated
func stale(gf entity.GitFolder) bool {
	return gf.RemoteURL != "" && time.Since(gf.FetchedAt) > staleAfter
}

func plural(nb int, one string, many string) string {
	if nb == 1 {
		return "1 " + one
	}
	return strconv.Itoa(nb) + " " + many
}

func fetchAge(gf entity.GitFolder) string {
	if gf.FetchedAt.IsZero() {
		return "never fetched"
	}
	age := time.Since(gf.FetchedAt)
	switch {
	case age < time.Minute:
		return "fetched just now"
	case age < time.Hour:
		return "fetched " + plural(int(age.Minutes()), "minute", "minutes") + " ago"
	case age < 24*time.Hour:
		return "fetched " + plural(int(age.Hours()), "hour", "hours") + " ago"
	case age < 60*24*time.Hour:
		return "fetched " + plural(int(age.Hours()/24), "day", "days") + " ago"
	}
	return "fetched " + plural(int(age.Hours()/24/30), "month", "months") + " ago"
}

// A multi-line error message must not break the row it is displayed in
var oneLine = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "\t", " ")

// fit truncates or pads s to exactly w cells
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = oneLine.Replace(s)
	if lipgloss.Width(s) > w {
		r := []rune(s)
		for len(r) > 0 && lipgloss.Width(string(r))+1 > w {
			r = r[:len(r)-1]
		}
		s = string(r) + "…"
	}
	return s + strings.Repeat(" ", w-lipgloss.Width(s))
}

// fitLeft is like fit but keeps the end of s, which is the meaningful part of a path
func fitLeft(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = oneLine.Replace(s)
	if lipgloss.Width(s) > w {
		r := []rune(s)
		for len(r) > 0 && lipgloss.Width(string(r))+1 > w {
			r = r[1:]
		}
		s = "…" + string(r)
	}
	return s + strings.Repeat(" ", w-lipgloss.Width(s))
}
