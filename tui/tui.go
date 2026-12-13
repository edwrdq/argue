package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/edwrdq/argue/analysis"
)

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
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	p := m.plies[m.cursor]
	board := drawBoard(p.FENAfter, p.Played, !m.white)

	s := fmt.Sprintf("\n  move %d  (ply %d of %d)   played: %s\n\n%s\n  ← → to step · q to quit\n",
		m.cursor/2+1, m.cursor+1, len(m.plies), p.Played, board)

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
