#!/bin/sh
set -eu

cd "$(dirname "$0")"
bin="$HOME/.local/bin"
mkdir -p "$bin"
version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)
go build -trimpath -ldflags "-X main.version=$version" -o "$bin/tfe" .
echo "Installed $bin/tfe"

case ":$PATH:" in
    *":$bin:"*) exit 0 ;;
esac

shell=${SHELL:-sh}
case "${shell##*/}" in
    zsh) rc="${ZDOTDIR:-$HOME}/.zshrc" ;;
    bash)
        rc="$HOME/.bashrc"
        if [ "$(uname -s)" = Darwin ]; then
            # macOS Terminal starts a login shell. Respect Bash's profile order.
            rc="$HOME/.bash_profile"
            for profile in "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile"; do
                if [ -f "$profile" ]; then
                    rc="$profile"
                    break
                fi
            done
        fi
        ;;
    fish) fish -c 'fish_add_path "$HOME/.local/bin"'
          echo "Open a new terminal to run tfe."
          exit 0 ;;
    *) rc="$HOME/.profile" ;;
esac
line='export PATH="$HOME/.local/bin:$PATH"'
if ! grep -Fqx "$line" "$rc" 2>/dev/null; then
    printf '\n%s\n' "$line" >> "$rc"
    echo "Updated $rc"
fi
echo "To run tfe in this terminal, run $line"
