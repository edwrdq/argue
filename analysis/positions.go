package analysis

import (
	"fmt"
	"strings"

	"github.com/notnil/chess"
)

type Ply struct {
	FEN    string
	Played string
	White  bool
}

func Positions(pgn string) ([]Ply, error) {
	opt, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return nil, fmt.Errorf("analysis: parsing pgn: %w", err)
	}
	game := chess.NewGame(opt)

	positions := game.Positions()
	moves := game.Moves()

	plies := make([]Ply, 0, len(moves))
	for i, m := range moves {
		plies = append(plies, Ply{
			FEN:    positions[i].String(),
			Played: m.String(),
			White:  i%2 == 0,
		})
	}
	return plies, nil
}
