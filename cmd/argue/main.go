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

	sf, err := engine.NewUCI("stockfish", "stockfish")
	if err != nil {
		log.Fatal(err)
	}
	defer sf.Close()

	weak, err := engine.NewUCI("weakfish", "stockfish")
	if err != nil {
		log.Fatal(err)
	}
	defer weak.Close()

	if err := weak.SetOption("Skill Level", "3"); err != nil {
		log.Fatal(err)
	}

	g := games[len(games)-1]
	plies, err := analysis.Positions(g.PGN)
	if err != nil {
		log.Fatal(err)
	}
	white := strings.EqualFold(g.White.Username, "edwrdq")

	fmt.Printf("\nthe council is reviewing %s vs %s...\n", g.White.Username, g.Black.Username)
	rulings, err := analysis.Council(context.Background(),
		[]engine.Engine{sf, weak}, plies, white, 300)
	if err != nil {
		log.Fatal(err)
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
			fmt.Printf("   %-10s %-6s −%-5d %s\n", v.Engine, v.Best, v.Loss, v.Label)
		}
	}
}
