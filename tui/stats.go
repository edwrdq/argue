package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/edwrdq/argue/stats"
)

var (
	winStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	drawStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	lossStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

type statsModel struct {
	rows   []stats.Record
	total  int
	cursor int
}

func (m statsModel) Init() tea.Cmd { return nil }

func (m statsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "down", "j":
			if m.cursor < len(m.rows)-1 {
				m.cursor++
			}
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		}
	}
	return m, nil
}

func colorResult(r string) string {
	switch r {
	case "W":
		return winStyle.Render(r)
	case "D":
		return drawStyle.Render(r)
	default:
		return lossStyle.Render(r)
	}
}

func (m statsModel) list() string {
	var b strings.Builder
	fmt.Fprintf(&b, "  your openings (%d games)\n\n", m.total)
	for i, r := range m.rows {
		marker := "  "
		if i == m.cursor {
			marker = "› "
		}
		fmt.Fprintf(&b, "%s%-26s %3d\n", marker, r.Opening, r.Games())
	}
	return b.String()
}

func (m statsModel) detail() string {
	r := m.rows[m.cursor]
	g := r.Games()

	const width = 30
	wn := r.W * width / g
	dn := r.D * width / g
	ln := width - wn - dn
	bar := winStyle.Render(strings.Repeat("█", wn)) +
		drawStyle.Render(strings.Repeat("█", dn)) +
		lossStyle.Render(strings.Repeat("█", ln))

	recent := r.Recent
	if len(recent) > 10 {
		recent = recent[len(recent)-10:]
	}
	var rs []string
	for _, x := range recent {
		rs = append(rs, colorResult(x))
	}

	return fmt.Sprintf("%s\n%d games · %dW %dD %dL · %d%%\n\n%s\n\nrecent: %s",
		r.Opening, g, r.W, r.D, r.L, r.W*100/g, bar, strings.Join(rs, " "))
}

func (m statsModel) View() tea.View {
	main := lipgloss.JoinHorizontal(lipgloss.Top, m.list(), "      ", m.detail())
	v := tea.NewView("\n" + main + "\n\n  ↑ ↓ to browse · q to quit\n")
	v.AltScreen = true
	return v
}

func RunStats(rows []stats.Record, total int) error {
	_, err := tea.NewProgram(statsModel{rows: rows, total: total}).Run()
	return err
}
