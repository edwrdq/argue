package stats

import (
	"slices"
	"strings"

	"github.com/edwrdq/argue/source"
)

type Record struct {
	Opening string
	W, D, L int
	Recent  []string
}

func (r Record) Games() int { return r.W + r.D + r.L }

type Filter struct {
	TimeClass string
	Color     string
	Full      bool
}

func Tally(games []source.Game, username string, f Filter) []Record {
	byOpening := map[string]*Record{}
	for _, g := range games {
		if g.Rules != "chess" {
			continue
		}
		if f.TimeClass != "" && g.TimeClass != f.TimeClass {
			continue
		}
		white := strings.EqualFold(g.White.Username, username)
		if f.Color == "white" && !white || f.Color == "black" && white {
			continue
		}

		name := g.Family()
		if f.Full {
			name = g.Opening()
		}
		r, ok := byOpening[name]
		if !ok {
			r = &Record{Opening: name}
			byOpening[name] = r
		}
		out := g.Outcome(username)
		switch out {
		case "W":
			r.W++
		case "D":
			r.D++
		default:
			r.L++
		}
		r.Recent = append(r.Recent, out)
	}

	var rows []Record
	for _, r := range byOpening {
		rows = append(rows, *r)
	}
	slices.SortFunc(rows, func(a, b Record) int { return b.Games() - a.Games() })
	return rows
}
