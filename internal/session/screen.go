package session

import (
	"fmt"
	"strings"

	"github.com/hinshun/vt10x"
)

// Glyph attribute flags matching vt10x unexported constants.
const (
	glyphReverse   int16 = 1 << 0
	glyphUnderline int16 = 1 << 1
	glyphBold      int16 = 1 << 2
	glyphItalic    int16 = 1 << 4
	glyphBlink     int16 = 1 << 5
)

// Colors at or above this threshold are special (DefaultFG, DefaultBG, etc.).
const specialColorThreshold vt10x.Color = 1 << 24

// renderScreen renders the current virtual terminal state as ANSI escape
// sequences suitable for sending to a newly connected client.
// The caller must ensure the terminal state is not being modified concurrently.
func renderScreen(vt vt10x.Terminal) []byte {
	cols, rows := vt.Size()
	var buf strings.Builder
	buf.Grow(cols * rows * 2)

	// Hide cursor, reset attributes, clear screen, home cursor.
	buf.WriteString("\033[?25l\033[0m\033[H\033[2J")

	prevFG := vt10x.DefaultFG
	prevBG := vt10x.DefaultBG
	var prevMode int16

	for y := 0; y < rows; y++ {
		if y > 0 {
			buf.WriteString("\r\n")
		}
		for x := 0; x < cols; x++ {
			g := vt.Cell(x, y)

			if g.FG != prevFG || g.BG != prevBG || g.Mode != prevMode {
				writeSGR(&buf, g.Mode, g.FG, g.BG)
				prevFG = g.FG
				prevBG = g.BG
				prevMode = g.Mode
			}

			ch := g.Char
			if ch == 0 {
				ch = ' '
			}
			buf.WriteRune(ch)
		}
	}

	// Reset attributes, position cursor, restore cursor visibility.
	buf.WriteString("\033[0m")
	cursor := vt.Cursor()
	fmt.Fprintf(&buf, "\033[%d;%dH", cursor.Y+1, cursor.X+1)
	if vt.CursorVisible() {
		buf.WriteString("\033[?25h")
	}

	return []byte(buf.String())
}

// writeSGR writes an SGR escape sequence for the given attributes and colors.
func writeSGR(buf *strings.Builder, mode int16, fg, bg vt10x.Color) {
	buf.WriteString("\033[0")

	if mode&glyphBold != 0 {
		buf.WriteString(";1")
	}
	if mode&glyphItalic != 0 {
		buf.WriteString(";3")
	}
	if mode&glyphUnderline != 0 {
		buf.WriteString(";4")
	}
	if mode&glyphBlink != 0 {
		buf.WriteString(";5")
	}
	if mode&glyphReverse != 0 {
		buf.WriteString(";7")
	}

	writeColorSGR(buf, fg, false)
	writeColorSGR(buf, bg, true)

	buf.WriteByte('m')
}

// writeColorSGR appends SGR parameters for a single color to buf.
func writeColorSGR(buf *strings.Builder, c vt10x.Color, isBG bool) {
	if c >= specialColorThreshold {
		return
	}

	if c < 8 {
		base := 30
		if isBG {
			base = 40
		}
		fmt.Fprintf(buf, ";%d", base+int(c))
		return
	}

	if c < 16 {
		base := 90
		if isBG {
			base = 100
		}
		fmt.Fprintf(buf, ";%d", base+int(c)-8)
		return
	}

	if c < 256 {
		if isBG {
			fmt.Fprintf(buf, ";48;5;%d", c)
		} else {
			fmt.Fprintf(buf, ";38;5;%d", c)
		}
		return
	}

	r := (c >> 16) & 0xFF
	g := (c >> 8) & 0xFF
	b := c & 0xFF
	if isBG {
		fmt.Fprintf(buf, ";48;2;%d;%d;%d", r, g, b)
	} else {
		fmt.Fprintf(buf, ";38;2;%d;%d;%d", r, g, b)
	}
}
