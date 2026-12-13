package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/edwrdq/argue/source"
	"github.com/edwrdq/argue/stats"
	"github.com/edwrdq/argue/tui"
	"github.com/spf13/cobra"
)

var statsFull bool
var statsTUI bool

var (
	statsMonths    int
	statsTimeClass string
	statsColor     string
)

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

		rows := stats.Tally(games, username, stats.Filter{
			TimeClass: statsTimeClass,
			Color:     statsColor,
			Full:      statsFull,
		})
		if len(rows) == 0 {
			return fmt.Errorf("no games matched those filters")
		}
		total := 0
		if statsTUI {
			return tui.RunStats(rows, total)
		}
		for _, r := range rows {
			total += r.Games()
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintf(w, "\n%d games across %d openings\n\n", total, len(rows))
		fmt.Fprintln(w, "OPENING\tGAMES\tW\tD\tL\tWIN%")
		for _, r := range rows {
			fmt.Fprintf(w, "%s\t%d\t%d\t%d\t%d\t%d%%\n",
				r.Opening, r.Games(), r.W, r.D, r.L, r.W*100/r.Games())
		}
		return w.Flush()
	},
}

func init() {
	statsCmd.Flags().IntVarP(&statsMonths, "months", "m", 3, "how many months of games")
	statsCmd.Flags().StringVar(&statsTimeClass, "time-class", "", "only rapid, blitz, bullet, or daily")
	statsCmd.Flags().StringVar(&statsColor, "color", "", "only games as white or black")
	statsCmd.Flags().BoolVar(&statsFull, "full", false, "show every variation instead of grouping by family")
	statsCmd.Flags().BoolVar(&statsTUI, "tui", false, "browse your openings interactively")
	rootCmd.AddCommand(statsCmd)
}
