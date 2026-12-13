package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/edwrdq/argue/analysis"
	"github.com/edwrdq/argue/engine"
	"github.com/edwrdq/argue/source"
	"github.com/edwrdq/argue/tui"
	"github.com/spf13/cobra"
)

var labelStyles = map[string]lipgloss.Style{
	"blunder":    lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true),
	"mistake":    lipgloss.NewStyle().Foreground(lipgloss.Color("208")),
	"inaccuracy": lipgloss.NewStyle().Foreground(lipgloss.Color("11")),
	"ok":         lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
}

func colorLabel(label string) string {
	return labelStyles[label].Render(label)
}

var (
	flagEngines []string
	flagGame    int
	flagTime    int
	flagTUI     bool
)

var rootCmd = &cobra.Command{
	Use:           "argue <chess.com username>",
	Short:         "Let a council of chess engines argue about your games",
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]
		ctx := context.Background()

		games, err := source.RecentGames(ctx, username, 1)
		if err != nil {
			return err
		}
		if flagGame < 1 || flagGame > len(games) {
			return fmt.Errorf("--game must be between 1 and %d", len(games))
		}
		g := games[len(games)-flagGame]

		plies, err := analysis.Positions(g.PGN)
		if err != nil {
			return err
		}
		if len(plies) == 0 {
			return fmt.Errorf("that game has no moves")
		}
		white := strings.EqualFold(g.White.Username, username)

		var engines []engine.Engine
		for _, spec := range flagEngines {
			name, path := parseEngine(spec)
			e, err := engine.NewUCI(name, path)
			if err != nil {
				return fmt.Errorf("starting %s: %w", name, err)
			}
			defer e.Close()
			engines = append(engines, e)
		}

		fmt.Printf("\nthe council (%d engines) is reviewing %s vs %s...\n",
			len(engines), g.White.Username, g.Black.Username)
		rulings, err := analysis.Council(ctx, engines, plies, white, flagTime)
		if flagTUI {
			return tui.Run(plies, rulings, white)
		}
		if err != nil {
			return err
		}

		for _, r := range rulings {
			flagged := false
			for _, v := range r.Votes {
				if v.Label != "ok" {
					flagged = true
				}
			}
			if !flagged {
				continue
			}

			fmt.Printf("\nmove %d: you played %s — council wanted %s (%d/%d agreed with you)\n",
				r.Index/2+1, r.Played, r.Consensus, r.Agree, len(r.Votes))
			for _, v := range r.Votes {
				lipgloss.Printf("   %-10s %-6s −%-5d %s\n", v.Engine, v.Best, v.Loss, colorLabel(v.Label))
			}
		}

		unanimousBlunders := 0
		perEngine := map[string]int{}

		for _, r := range rulings {
			allBlunder := true
			for _, v := range r.Votes {
				perEngine[v.Engine] += v.Loss
				if v.Label != "blunder" {
					allBlunder = false
				}
			}
			if allBlunder {
				unanimousBlunders++
			}
		}

		fmt.Printf("\n── the council's ruling ──\n")
		fmt.Printf("your moves reviewed: %d\n", len(rulings))
		lipgloss.Printf("unanimous blunders:  %s\n", labelStyles["blunder"].Render(fmt.Sprint(unanimousBlunders)))
		for _, e := range engines {
			avg := perEngine[e.Name()] / len(rulings)
			fmt.Printf("%-10s avg loss: %d cp/move\n", e.Name(), avg)
		}

		return nil
	},
}

func init() {
	rootCmd.Flags().BoolVar(&flagTUI, "tui", false, "interactive mode: step through the game")
	rootCmd.Flags().StringArrayVarP(&flagEngines, "engine", "e", []string{"stockfish"}, "engine as name=path (repeatable)")
	rootCmd.Flags().IntVarP(&flagGame, "game", "g", 1, "which game: 1 = most recent")
	rootCmd.Flags().IntVarP(&flagTime, "time", "t", 300, "ms per position per engine")
}

func parseEngine(s string) (name, path string) {
	if n, p, ok := strings.Cut(s, "="); ok {

		return n, p
	}
	return s, s
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "argue:", err)
		os.Exit(1)
	}
}
