#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN_DIR="$HOME/.local/bin"
DESIGNKIT_BIN="$BIN_DIR/designkit"
DRY_RUN=0

usage() {
    cat <<'EOF'
Usage: install.sh [OPTIONS]

Build and install the static `designkit` Go CLI into $HOME/.local/bin/designkit.

Options:
  --dry-run   Preview build and install steps without modifying files
  -h, --help  Show this help message and exit
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        --dry-run)
            DRY_RUN=1
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            echo "Error: Unknown option: $1" >&2
            usage >&2
            exit 2
            ;;
    esac
done

if ! command -v go >/dev/null 2>&1; then
    echo "Error: go toolchain not found in PATH." >&2
    exit 1
fi

run_cmd() {
    if [[ "$DRY_RUN" -eq 1 ]]; then
        printf '[dry-run]'
        printf ' %q' "$@"
        printf '\n'
    else
        "$@"
    fi
}

run_cmd mkdir -p "$BIN_DIR"
if [[ "$DRY_RUN" -eq 1 ]]; then
    printf '[dry-run] (cd %q && go build -o %q ./cli/cmd/designkit)\n' "$SCRIPT_DIR" "$DESIGNKIT_BIN"
else
    (cd "$SCRIPT_DIR" && go build -o "$DESIGNKIT_BIN" ./cli/cmd/designkit)
    chmod +x "$DESIGNKIT_BIN"
    echo "Installed designkit CLI to $DESIGNKIT_BIN"
fi
