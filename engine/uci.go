package engine

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type UCIEngine struct {
	name   string
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Scanner
}

func NewUCI(name, path string) (*UCIEngine, error) {
	cmd := exec.Command(path)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("engine: starting %s: %w", path, err)
	}

	e := &UCIEngine{name: name, cmd: cmd, stdin: stdin, stdout: bufio.NewScanner(stdoutPipe)}

	e.send("uci")
	if _, err := e.readUntil("uciok"); err != nil {
		return nil, err
	}
	return e, nil

}

func (e *UCIEngine) Name() string { return e.name }

func (e *UCIEngine) send(line string) {
	fmt.Fprintln(e.stdin, line)
}

func (e *UCIEngine) readUntil(prefix string) (string, error) {
	for e.stdout.Scan() {
		line := e.stdout.Text()
		if strings.HasPrefix(line, prefix) {
			return line, nil
		}
	}
	return "", fmt.Errorf("engine %s: closed before sending %q", e.name, prefix)
}

func (e *UCIEngine) Analyze(ctx context.Context, fen string, movetimeMs int) (Eval, error) {
	if err := ctx.Err(); err != nil {
		return Eval{}, err
	}

	e.send("position fen " + fen)
	e.send(fmt.Sprintf("go movetime %d", movetimeMs))

	var ev Eval
	for e.stdout.Scan() {
		line := e.stdout.Text()

		if strings.HasPrefix(line, "info") {
			if strings.HasPrefix(line, "info string") && strings.Contains(line, "ERROR") {
				fmt.Fprintln(os.Stderr, e.name+":", line)
			}
			parseScore(line, &ev)
			continue
		}
		if strings.HasPrefix(line, "bestmove") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				ev.BestMove = fields[1]
			}
			return ev, nil
		}
	}
	if err := e.stdout.Err(); err != nil {
		return Eval{}, fmt.Errorf("engine %s: reading output: %w", e.name, err)
	}
	waitErr := e.cmd.Wait()
	return Eval{}, fmt.Errorf("engine %s: closed during analysis (%v)", e.name, waitErr)
}

func parseScore(line string, ev *Eval) {
	fields := strings.Fields(line)
	for i := 0; i+2 < len(fields); i++ {
		if fields[i] != "score" {
			continue
		}
		n, err := strconv.Atoi(fields[i+2])
		if err != nil {
			return
		}
		switch fields[i+1] {
		case "cp":
			ev.CP, ev.Mate = n, 0
		case "mate":
			ev.Mate = n
		}
		return
	}
}

func (e *UCIEngine) Close() error {
	e.send("quit")
	e.stdin.Close()
	return e.cmd.Wait()
}

func (e *UCIEngine) SetOption(name, value string) error {
	e.send(fmt.Sprintf("setoption name %s value %s", name, value))
	e.send("isready")
	_, err := e.readUntil("readyok")
	return err
}
