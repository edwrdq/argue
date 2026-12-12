package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/edwrdq/argue/analysis"
	"github.com/edwrdq/argue/engine"
	"github.com/edwrdq/argue/source"
)

func main() {
	games, err := source.RecentGames(context.Background(), "edwrdq")
	if err != nil {
		log.Fatal(err)
	}

	for _, g := range games {
		plies, err := analysis.Positions(g.PGN)
		if err != nil {
			fmt.Println("couldn't parse game:", err)
			continue
		}
		if len(plies) == 0 {
			continue
		}
		fmt.Printf("%s (%d) vs %s (%d) - %s / %s - %d plies, first %s\n",
			g.White.Username, g.White.Rating,
			g.Black.Username, g.Black.Rating,
			g.White.Result, g.Black.Result,
			len(plies), plies[0].Played)
	}

	sf, err := engine.NewUCI("stockfish")
	if err != nil {
		log.Fatal(err)
	}
	defer sf.Close()

	g := games[len(games)-1]
	plies, err := analysis.Positions(g.PGN)
	if err != nil {
		log.Fatal(err)
	}
	white := strings.EqualFold(g.White.Username, "edwrdq")

	fmt.Printf("\nanalyzing %s vs %s...\n", g.White.Username, g.Black.Username)
	verdicts, err := analysis.AnalyzeGame(context.Background(), sf, plies, white, 500)
	if err != nil {
		log.Fatal(err)
	}

	for _, v := range verdicts {
		if v.Label == "ok" {
			continue
		}
		fmt.Printf("move %d: you played %s, best was %s  (−%d)  %s\n",
			v.Index/2+1, v.Ply.Played, v.Best, v.Loss, v.Label)
	}
}
