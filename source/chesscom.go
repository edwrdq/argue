package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Game struct {
	URL       string `json:"url"`
	PGN       string `json:"pgn"`
	TimeClass string `json:"time_class"`
	Rules     string `json:"rules"`
	ECO       string `json:"eco"`
	White     Player `json:"white"`
	Black     Player `json:"black"`
}

func (g Game) Opening() string {
	if g.ECO == "" {
		return "Unknown"
	}
	name := g.ECO[strings.LastIndex(g.ECO, "/")+1:]
	if i := strings.IndexAny(name, "0123456789"); i > 0 {
		name = name[:i]
	}
	return strings.TrimSpace(strings.ReplaceAll(name, "-", " "))
}

func (g Game) Family() string {
	words := strings.Fields(g.Opening())
	for i, w := range words {
		switch w {
		case "Opening", "Defense", "Game", "Gambit", "Attack", "System":
			return strings.Join(words[:i+1], " ")
		}
	}
	return g.Opening()
}

func (g Game) Outcome(username string) string {
	me := g.Black
	if strings.EqualFold(g.White.Username, username) {
		me = g.White
	}
	switch me.Result {
	case "win":
		return "W"
	case "agreed", "repetition", "stalemate", "insufficient", "50move", "timevsinssuficient":
		return "D"
	default:
		return "L"
	}
}

type Player struct {
	Username string `json:"username"`
	Rating   int    `json:"rating"`
	Result   string `json:"result"`
}

var httpClient = &http.Client{Timeout: 20 * time.Second}

func getJSON(ctx context.Context, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("chesscom: building request: %w", err)
	}
	req.Header.Set("User-Agent", "argue")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("chesscom: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("chesscom: user not found")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("chesscom: %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func RecentGames(ctx context.Context, username string, months int) ([]Game, error) {
	var archives struct {
		Archives []string `json:"archives"`
	}
	url := "https://api.chess.com/pub/player/" + username + "/games/archives"
	if err := getJSON(ctx, url, &archives); err != nil {
		return nil, err
	}

	if len(archives.Archives) == 0 {
		return nil, fmt.Errorf("chesscom: no games found for %s", username)
	}

	start := max(0, len(archives.Archives)-months)
	var games []Game
	for _, archiveURL := range archives.Archives[start:] {
		var month struct {
			Games []Game `json:"games"`
		}
		if err := getJSON(ctx, archiveURL, &month); err != nil {
			return nil, err
		}
		games = append(games, month.Games...)
	}
	return games, nil
}
