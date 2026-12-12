package analysis

import (
	"context"
	"fmt"

	"github.com/edwrdq/argue/engine"
)

type Verdict struct {
	Index int
	Ply   Ply
	Best  string
	Loss  int
	Label string
}

func score(ev engine.Eval) int {
	switch {
	case ev.Mate > 0:
		return 10000 - ev.Mate
	case ev.Mate < 0:
		return -10000 - ev.Mate
	default:
		return ev.CP
	}
}

func AnalyzeGame(ctx context.Context, eng engine.Engine, plies []Ply, white bool, ms int) ([]Verdict, error) {
	evals := make([]engine.Eval, len(plies)+1)
	for i, p := range plies {
		ev, err := eng.Analyze(ctx, p.FEN, ms)
		if err != nil {
			return nil, fmt.Errorf("ply %d (%s), fen %q: %w", i, p.Played, p.FEN, err)
		}
		evals[i] = ev
	}
	final, err := eng.Analyze(ctx, plies[len(plies)-1].FENAfter, ms)
	if err != nil {
		return nil, fmt.Errorf("final position, fen %q: %w", plies[len(plies)-1].FENAfter, err)
	}
	evals[len(plies)] = final

	var out []Verdict
	for i, p := range plies {
		if p.White != white {
			continue
		}
		before := score(evals[i])
		after := -score(evals[i+1])
		loss := before - after
		if p.Played == evals[i].BestMove {
			loss = 0
		}
		if loss < 0 {
			loss = 0
		}
		out = append(out, Verdict{
			Index: i,
			Ply:   p,
			Best:  evals[i].BestMove,
			Loss:  loss,
			Label: Classify(loss),
		})
	}
	return out, nil
}
