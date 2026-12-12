package main

import (
	"context"
	"fmt"
	"log"

	"github.com/edwrdq/argue/analysis"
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
}
