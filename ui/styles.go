package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/yodamad/heimdall/entity"
)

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
// the documentation stays true on both themes : what is bright on a dark terminal is the same
// color, darkened, on a light one. Anything added here needs both sides filled in, as a missing
// one is neither a compile error nor a failing test, only a color missing on one theme.

// What is secondary, or not known yet
var dimColor = lipgloss.AdaptiveColor{Light: "#6B7684", Dark: "#6E7B8B"}

// The state colors, from warm to cold as urgency decreases. They are used for the state only.
// Typed as AdaptiveColor rather than as the TerminalColor interface, so that a color with a dark
// side only cannot be slipped in where these flow.
var stateColors = map[state]lipgloss.AdaptiveColor{
	stateBroken:  {Light: "#B3261E", Dark: "#E5484D"},
	stateBehind:  {Light: "#B45309", Dark: "#F5A524"},
	stateDirty:   {Light: "#7A6A00", Dark: "#E9D66B"},
	stateAhead:   {Light: "#0F766E", Dark: "#5BC8AF"},
	stateClean:   {Light: "#2E7D32", Dark: "#6BBF59"},
	stateLoading: dimColor,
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
	activityStyle = lipgloss.NewStyle().Bold(true).Foreground(inkColor).Background(stateColors[stateBehind])
	busyStyle     = lipgloss.NewStyle().Bold(true).Foreground(flightColor)
	noticeStyle   = lipgloss.NewStyle().Bold(true).Foreground(inkColor).Background(stateColors[stateBehind])
	selectColor   = lipgloss.AdaptiveColor{Light: "#2F5FD0", Dark: "#9DB8FF"}
	cursorColor   = lipgloss.AdaptiveColor{Light: "#DDE3EC", Dark: "#2B3340"}
	// The ink written on a filled badge or bar, never on the background of the terminal : it is
	// the one color which is light on a light terminal, as the fill under it is dark there
	inkColor = lipgloss.AdaptiveColor{Light: "#F5F7FA", Dark: "#10141C"}
	// The meter of the run panel is read as the band under the header : what is done in the color
	// of a repository needing nothing, what is in flight in the color of a repository worked on,
	// and what is left in the quiet track the cursor is drawn on
	flightColor = lipgloss.AdaptiveColor{Light: "#2F5FD0", Dark: "#9DB8FF"}
	trackColor  = lipgloss.AdaptiveColor{Light: "#DDE3EC", Dark: "#2B3340"}
)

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
