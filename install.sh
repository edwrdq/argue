#!/bin/sh
# installs argue (github.com/edwrdq/argue)
set -eu

PKG="github.com/edwrdq/argue/cmd/argue@latest"

info() { printf '\033[1;36m==>\033[0m %s\n' "$1"; }
warn() { printf '\033[1;33m==>\033[0m %s\n' "$1"; }
fail() { printf '\033[1;31merror:\033[0m %s\n' "$1" >&2; exit 1; }

if ! command -v go >/dev/null 2>&1; then
    fail "Go is not installed. Get it from https://go.dev/dl/ and re-run this script."
fi
info "Using $(go version)"

info "Installing $PKG"
go install "$PKG" || fail "go install failed"

GOBIN="$(go env GOBIN)"
if [ -z "$GOBIN" ]; then
    GOBIN="$(go env GOPATH)/bin"
fi
info "Installed to $GOBIN/argue"

case ":$PATH:" in
    *":$GOBIN:"*) ;;
    *)
        warn "$GOBIN is not on your PATH. Add it:"
        echo "    bash/zsh:  echo 'export PATH=\"\$PATH:$GOBIN\"' >> ~/.bashrc"
        echo "    fish:      fish_add_path $GOBIN"
        ;;
esac

if ! command -v stockfish >/dev/null 2>&1; then
    warn "Stockfish not found. argue needs at least one UCI engine:"
    echo "    macOS:          brew install stockfish"
    echo "    Ubuntu/Debian:  sudo apt install stockfish"
    echo "    Arch (AUR):     paru -S stockfish"
    echo "    or download:    https://stockfishchess.org/download/"
fi

info "Done! Try: argue <chess.com username>   or   argue stats <chess.com username>"