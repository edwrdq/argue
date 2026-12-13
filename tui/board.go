package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var glyphs = map[rune]string{
	'k': "♚", 'q': "♛", 'r': "♜", 'b': "♝", 'n': "♞",
	'p': "♟\uFE0E",
}

var whiteGlyphs = map[rune]string{
	'k': "♔", 'q': "♕", 'r': "♖", 'b': "♗", 'n': "♘", 'p': "♙",
}

var (
	lightSq = lipgloss.Color("#f0d9b5")
	darkSq  = lipgloss.Color("#b58863")
	lightHi = lipgloss.Color("#cdd26a")
	darkHi  = lipgloss.Color("#aaa23a")
	blackFg = lipgloss.Color("#000000")
)

func drawBoard(fen, played string, flip bool) string {
	var grid [8][8]rune
	rows := strings.Split(strings.Fields(fen)[0], "/")
	for r, row := range rows {
		c := 0
		for _, ch := range row {
			if ch >= '1' && ch <= '8' {
				c += int(ch - '0')
				continue
			}
			grid[r][c] = ch
			c++
		}
	}

	hi := map[string]bool{}
	if len(played) >= 4 {
		hi[played[0:2]] = true
		hi[played[2:4]] = true
	}

	var b strings.Builder
	for i := 0; i < 8; i++ {
		r := i
		if flip {
			r = 7 - i
		}
		rank := 8 - r
		b.WriteString(string(rune('0'+rank)) + " ")

		for j := 0; j < 8; j++ {
			c := j
			if flip {
				c = 7 - j
			}
			square := string(rune('a'+c)) + string(rune('0'+rank))
			light := (r+c)%2 == 0

			bg := darkSq
			switch {

			case light && hi[square]:
				bg = lightHi
			case light:
				bg = lightSq
			case hi[square]:
				bg = darkHi
			}

			style := lipgloss.NewStyle().Background(bg)
			piece := grid[r][c]
			text := "   "
			if piece != 0 {
				lower := []rune(strings.ToLower(string(piece)))[0]
				glyph := glyphs[lower]
				if piece >= 'A' && piece <= 'Z' {
					glyph = whiteGlyphs[lower]
				}
				style = style.Foreground(blackFg).Bold(true)
				text = " " + glyph + " "
			}
			b.WriteString(style.Render(text))
		}
		b.WriteString("\n")
	}

	files := "  "
	for j := 0; j < 8; j++ {
		c := j
		if flip {
			c = 7 - j
		}
		files += " " + string(rune('a'+c)) + " "
	}
	b.WriteString(files + "\n")
	return b.String()
}
