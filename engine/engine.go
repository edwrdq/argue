package engine

import (
	"context"
)

type Eval struct {
	BestMove string
	CP       int
	Mate     int
}

type Engine interface {
	Name() string
	Analyse(ctx context.Context, fen string, movetimeMs int) (Eval, error)
	Close() error
}
