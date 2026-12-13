# argue

a council of chess engines reviews your chess.com games, and argues about them 

`argue` pulls your recent games, runs **every** engine you give it in parallel over each of your moves, and shows where they agree you messed up (and where they disagreed). it also breaks down your record of openings across months of games, no engine needed. 

```
$ argue edwrdq -e stockfish -e julia=./engines/julia

the council (2 engines) is reviewing edward17395 vs edwrdq...

move 14: you played d5d4 — council wanted d8c7 (0/2 agreed with you)
   stockfish  d8c7   −423   blunder
   julia      d8c7   −303   blunder
 
── the council's ruling ──
your moves reviewed: 20
unanimous blunders:  1
stockfish  avg loss: 73 cp/move
julia      avg loss: 57 cp/move
```

![argue tui](docs/screenshot.png)

## install 

**quick install** (needs Go 1.22+):

```sh
curl -fsSL https://raw.githubusercontent.com/edwrdq/argue/main/install.sh | sh
```

you need **Go 1.22+** and at least one UCI engine (stockfish by default)

```sh 
go install github.com/edwrdq/argue/cmd/argue@latest
```

make sure `$(go env GOPATH)/bin` is on your `PATH`, or grab a binary from [Releases](https://github.com/edwrdq/argue/releases).


**stockfish:**

```sh
brew install stockfish          # macOS
sudo apt install stockfish      # Ubuntu / Debian
paru -S stockfish               # Arch (AUR)
``` 

or download it from [stockfishchess.org](https://stockfishchess.org/download/)

## usage 

### review a game 

```sh 
argue <chess.com username>                   # most recent game, stockfish
argue edwrdq --game 3                        # 3rd most recent game
argue edwrdq --time 500                      # think longer (ms per position)
argue edwrdq -e stockfish -e julia=./julia   # a council of two
argue edwrdq --tui                           # step through it on a board
```

| Flag | Default | What it does |
|---|---|---|
| `-e, --engine` | `stockfish` | engine as `name=path` (or just `path`). Repeat to add more. |
| `-g, --game` | `1` | which game: 1 = most recent |
| `-t, --time` | `300` | milliseconds per position, per engine |
| `--tui` | off | interactive board view |
 
**TUI keys:** `←/→` (or `h/l`) step through moves · `n/p` next/previous flagged move · `q` quit

### opening stats

```sh
argue stats edwrdq                                    # last 3 months, grouped by opening family
argue stats edwrdq --time-class rapid --color white   # filter
argue stats edwrdq --months 6 --full                  # every variation, 6 months
argue stats edwrdq --tui                              # browse with W/D/L bars + recent results
```

```
194 games across 34 openings
 
OPENING                     GAMES   W    D   L    WIN%
Kings Pawn Opening          46      22   1   23   47%
Petrovs Defense             20      10   1   9    50%
Scandinavian Defense        14      4    1   9    28%
```

no engine is needed — it uses the opening chess.com tags each game with, so it's done instantly. opening names describe positions, not your side . scandinavian defense in white games, for example, means it was played against you. 

| Flag | Default | What it does |
|---|---|---|
| `-m, --months` | `3` | how many months of games |
| `--time-class` | all | `rapid`, `blitz`, `bullet` or `daily` |
| `--color` | both | `white` or `black` |
| `--full` | off | every variation instead of opening families |
| `--tui` | off | browse interactively |

## summoning more engines 

any UCI engine works. some cool ones: 

- **[Julia](https://github.com/anandh8x/julia)** — a Rust engine whose evaluation net is 984 bytes (which is cool as hell if u ask me >.<) , grown from a Mandelbrot seed . build with `cargo build --release` in its `engine/` folder 
- **[Leela Chess Zero](https://lczero.org/)** — a big neural net that runs on your GPU
- **Berserk, Obsidian, Ethereal** — strong open-source engines, single binary for each.

engines dont score on the same scale, so the council votes on best moves, and each engine judges losses with its own numbers

## how it works 
yes claude made this chart cuz i saw it do it once and it was really cool and idk how to do this

```mermaid
flowchart LR
    A[chess.com API] --> B[PGN → positions]
    B --> C{the council}
    C --> D[stockfish]
    C --> E[julia]
    C --> F[any UCI engine]
    D --> G[verdicts]
    E --> G
    F --> G
    A --> H[opening stats]
```

 
```
cmd/argue/   the CLI (cobra)
source/      fetches games from the chess.com public API (no key needed)
engine/      a UCI wrapper — starts any engine as a child process and talks to it over pipes
analysis/    PGN → positions, per-move centipawn loss, and the council
stats/       records by opening family
tui/         the interactive board and stats browser (bubbletea + lipgloss)
```

for each of your moves, every engine evaluates the position before and after it. the difference is how many centipawns you gave away:

| Loss | Verdict |
|---|---|
| 300+ | blunder |
| 100+ | mistake |
| 50+ | inaccuracy |

all engines run at the same time in goroutines, so a council of three takes about as long as one engine

## roadmap 

- [x] stats across many games: record by opening
- [ ] lichess as a game source
- [ ] engine options from the CLI (e.g. Stockfish skill level)
- [ ] `--deep` stats: average centipawn loss per opening
- [ ] `--json` output

## why

built for Hack Club voyage, my second Go project. i am SICK of looking for free game analysis stuff and its all vibecoded anyways, and im not paying for chess.com thingy

## ai usage 

used claude for quick questions and some formatting symbols
