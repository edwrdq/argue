package analysis

import (
	"context"
	"errors"
	"sync"

	"github.com/edwrdq/argue/engine"
)

type Vote struct {
	Engine string
	Best   string
	Loss   int
	Label  string
}

type Ruling struct {
	Index     int
	Played    string
	Votes     []Vote
	Consensus string
	Agree     int
}

func Council(ctx context.Context, engines []engine.Engine, plies []Ply, white bool, ms int) ([]Ruling, error) {
	results := make([][]Verdict, len(engines))
	errs := make([]error, len(engines))

	var wg sync.WaitGroup
	for i, eng := range engines {
		wg.Add(1)
		go func(i int, eng engine.Engine) {
			defer wg.Done()
			results[i], errs[i] = AnalyzeGame(ctx, eng, plies, white, ms)
		}(i, eng)
	}
	wg.Wait()

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	rulings := make([]Ruling, len(results[0]))
	for j := range rulings {
		r := Ruling{Index: results[0][j].Index, Played: results[0][j].Ply.Played}
		tally := map[string]int{}

		for i, eng := range engines {
			v := results[i][j]
			r.Votes = append(r.Votes, Vote{Engine: eng.Name(), Best: v.Best, Loss: v.Loss, Label: v.Label})
			tally[v.Best]++
			if v.Best == r.Played {
				r.Agree++
			}
		}

		best := 0
		for move, count := range tally {
			if count > best {
				best, r.Consensus = count, move
			}
		}
		rulings[j] = r
	}
	return rulings, nil
}
