package source

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Game struct {
	URL   string `json:"url"`
	PGN   string `json:"pgn"`
	White Player `json:"white"`
	Black Player `json:"black"`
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

func RecentGames(ctx context.Context, username string) ([]Game, error) {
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

	latest := archives.Archives[len(archives.Archives)-1]

	var month struct {
		Games []Game `json:"games"`
	}
	if err := getJSON(ctx, latest, &month); err != nil {
		return nil, err
	}

	return month.Games, nil
}
