package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/edwrdq/argue/source"
	"github.com/spf13/cobra"
)

var statsFull bool

var (
	statsMonths    int
	statsTimeClass string
	statsColor     string
)

type record struct {
	opening string
	w, d, l int
}

func (r record) games() int { return r.w + r.d + r.l }

var statsCmd = &cobra.Command{
	Use:   "stats <chess.com username>",
	Short: "Your record by opening across recent games(no engine needed)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]
		games, err := source.RecentGames(context.Background(), username, statsMonths)
		if err != nil {
			return err
		}

		byOpening := map[string]*record{}
		total := 0
		for _, g := range games {
			if g.Rules != "chess" {
				continue
			}
			if statsTimeClass != "" && g.TimeClass != statsTimeClass {
				continue
			}
			white := strings.EqualFold(g.White.Username, username)
			if statsColor == "white" && !white || statsColor == "black" && white {
				continue
			}

			name := g.Family()
			if statsFull {
				name = g.Opening()
			}
			r, ok := byOpening[name]
			if !ok {
				r = &record{opening: name}
				byOpening[name] = r
			}
			switch g.Outcome(username) {
			case "W":
				r.w++
			case "D":
				r.d++
			default:
				r.l++
			}
			total++
		}
		if total == 0 {
			return fmt.Errorf("no games matched those filters")
		}

		var rows []record
		for _, r := range byOpening {
			rows = append(rows, *r)
		}
		slices.SortFunc(rows, func(a, b record) int {
			return b.games() - a.games()
		})

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintf(w, "\n%d games across %d openings\n\n", total, len(rows))
		fmt.Fprintln(w, "OPENING\tGAMES\tW\tD\tL\tWIN%")
		for _, r := range rows {
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d%%\n",
				r.opening, r.games(), r.w, r.d, r.l, r.w*100/r.games())
		}
		return w.Flush()
	},
}

func init() {
	statsCmd.Flags().IntVarP(&statsMonths, "months", "m", 3, "how many months of games")
	statsCmd.Flags().StringVar(&statsTimeClass, "time-class", "", "only rapid, blitz, bullet, or daily")
	statsCmd.Flags().StringVar(&statsColor, "color", "", "only games as white or black")
	statsCmd.Flags().BoolVar(&statsFull, "full", false, "show every variation instead of grouping by family")
	rootCmd.AddCommand(statsCmd)
}
