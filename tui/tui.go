package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/edwrdq/argue/analysis"
)

var labelColors = map[string]lipgloss.Style{
	"blunder":    lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true),
	"mistake":    lipgloss.NewStyle().Foreground(lipgloss.Color("208")),
	"inaccuracy": lipgloss.NewStyle().Foreground(lipgloss.Color("11")),
	"ok":         lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
}

func (m model) votesPanel() string {
	r, ok := m.rulings[m.cursor]
	if !ok {
		return "  opponent's move\n  (the council only judges you)"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "  the council says:\n\n")
	for _, v := range r.Votes {
		label := labelColors[v.Label].Render(v.Label)
		fmt.Fprintf(&b, "  %-10s %-6s −%-5d %s\n", v.Engine, v.Best, v.Loss, label)
	}
	fmt.Fprintf(&b, "\n  %d/%d agreed with you", r.Agree, len(r.Votes))
	return b.String()
}

type model struct {
	plies   []analysis.Ply
	rulings map[int]analysis.Ruling
	cursor  int
	white   bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "right", "l":
			if m.cursor < len(m.plies)-1 {
				m.cursor++
			}
		case "left", "h":
			if m.cursor > 0 {
				m.cursor--
			}
		case "n":
			for i := m.cursor + 1; i < len(m.plies); i++ {
				if m.flagged(i) {
					m.cursor = i
					break
				}
			}
		case "p":
			for i := m.cursor - 1; i >= 0; i-- {
				if m.flagged(i) {
					m.cursor = i
					break
				}
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	p := m.plies[m.cursor]
	board := drawBoard(p.FENAfter, p.Played, !m.white)
	main := lipgloss.JoinHorizontal(lipgloss.Top, board, "    ", m.votesPanel())

	s := fmt.Sprintf("\n  move %d  (ply %d of %d)   played: %s\n\n%s\"  ← → step · n/p next/prev mistake · q quit\n",
		m.cursor/2+1, m.cursor+1, len(m.plies), p.Played, main)

	v := tea.NewView(s)
	v.AltScreen = true
	return v
}

func Run(plies []analysis.Ply, rulings []analysis.Ruling, white bool) error {
	byIndex := map[int]analysis.Ruling{}
	for _, r := range rulings {
		byIndex[r.Index] = r
	}
	_, err := tea.NewProgram(model{plies: plies, rulings: byIndex, white: white}).Run()
	return err
}

func (m model) flagged(i int) bool {
	r, ok := m.rulings[i]
	if !ok {
		return false
	}
	for _, v := range r.Votes {
		if v.Label != "ok" {
			return true
		}
	}
	return false
}
