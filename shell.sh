# Source this file in bash or zsh to enable tfecd.
tfecd() {
    local result destination
    result=$(mktemp) || return 1
    if command tfe --cwd-file "$result" "$@"; then
        destination=$(cat "$result")
        rm -f -- "$result"
        if [ -n "$destination" ]; then
            builtin cd -- "$destination"
        fi
    else
        rm -f -- "$result"
        return 1
    fi
}
