#compdef backscratcher
# zsh completion for backscratcher. Load it after compinit with: source <(backscratcher completion zsh)
# The candidates come from "backscratcher __complete"; this script only passes the words on.
_backscratcher() {
    local -a candidates
    candidates=("${(@f)$(backscratcher __complete "--cur=${words[CURRENT]}" "${(@)words[2,CURRENT-1]}" 2>/dev/null)}")
    candidates=(${candidates:#})
    if (( ${#candidates} == 0 )); then
        _files
    elif [[ ${candidates[1]} == *= ]]; then
        # An argument name ends with "=": do not add a space after it.
        compadd -S '' -- "${candidates[@]}"
    else
        compadd -- "${candidates[@]}"
    fi
}
compdef _backscratcher backscratcher
