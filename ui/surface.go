package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/yodamad/heimdall/commons"
)

// Heimdall paints its own surface, so that a theme is a theme and not a guess about the terminal:
// the light one is light whatever the terminal behind it is. The whole frame is painted in one
// place, at the end of View, rather than by every style of styles.go.
//
// A surface is a background and the ink written on it, see textColor : painting only the
// background would leave what has no color of its own in the foreground of the terminal, which is
// the wrong one as soon as the theme and the terminal disagree.
//
// It has to be done on the composed frame because lipgloss ends every span with a full reset.
// A background and a foreground set on an outer style therefore survive only up to the first
// inner span: what follows it on the line falls back to the colors of the terminal, a hole in the
// surface. So painting means re-stating both after every reset, which paintSurface does. The
// alternative, colors on every leaf style, would leave the bare strings concatenated between them
// unpainted, and there are many : the dividers, the single space prefixes, the padding built with
// strings.Repeat.

// The escape sequence ending every lipgloss span, after which the background has to be stated
// again
const ansiReset = "\x1b[0m"

// surfaceSeq is the escape sequence stating the surface of the theme in force : its background,
// and with it the default ink written on that background. Both or neither, because a reset drops
// the two together, and because a surface without its ink is the defect this fixes : what carries
// no Foreground of its own would keep the foreground of the terminal, which is a near-white on a
// dark terminal and unreadable once the light surface is painted under it.
//
// It is the empty string when nothing is to be painted : with --no-color, or on a terminal which
// takes no color at all. Painting is the only thing which reads it, so returning nothing here is
// what turns painting off.
func surfaceSeq() string {
	if commons.NoColor {
		return ""
	}
	profile := lipgloss.ColorProfile()
	if profile == termenv.Ascii {
		return ""
	}
	background := profile.Color(surfaceHex())
	ink := profile.Color(textHex())
	if background == nil || ink == nil {
		return ""
	}
	// One sequence rather than two : the frame is repainted at every key and this is stated once
	// per reset, of which a full screen holds hundreds
	return termenv.CSI + background.Sequence(true) + ";" + ink.Sequence(false) + "m"
}

// paintSurface fills the frame with the surface of the theme in force: every line is stated to be on it,
// keeps it across the resets of the spans it holds, and is padded to the full width so that no
// line stops short and shows the terminal through. A line longer than the width is left alone
// rather than cut, as cutting it would eat an escape sequence and bleed the color into the rest.
//
// Width is counted with lipgloss.Width, which skips the escape sequences, so a line already
// holding colors is padded by what it shows and not by what it weighs.
func paintSurface(frame string, width int) string {
	seq := surfaceSeq()
	if seq == "" || width <= 0 {
		return frame
	}
	lines := strings.Split(frame, "\n")
	for i, line := range lines {
		visible := lipgloss.Width(line)
		// The surface is stated again after every reset, so that what follows an inner span stays
		// on it, in its ink, instead of falling back to the colors of the terminal
		painted := seq + strings.ReplaceAll(line, ansiReset, ansiReset+seq)
		if pad := width - visible; pad > 0 {
			painted += strings.Repeat(" ", pad)
		}
		lines[i] = painted + ansiReset
	}
	return strings.Join(lines, "\n")
}
