# bash completion for backscratcher. Load it with: source <(backscratcher completion bash)
# The candidates come from "backscratcher __complete"; this script only passes the words on.
_backscratcher_complete() {
    # Split the line up to the cursor on white space (COMP_WORDS also splits on "=" and ":",
    # which argument names such as KEY= contain).
    local line=${COMP_LINE:0:COMP_POINT} cur=""
    local -a words
    read -r -a words <<<"$line"
    if [[ -n $line && $line != *[[:space:]] ]]; then
        cur=${words[${#words[@]}-1]}
        words=("${words[@]:0:${#words[@]}-1}")
    fi
    # Take the words after the program name before IFS changes: bash 3.2 joins the elements of a
    # quoted array slice with the first character of IFS.
    local -a args=("${words[@]:1}")
    local IFS=$'\n'
    COMPREPLY=($(backscratcher __complete "--cur=$cur" "${args[@]}" 2>/dev/null))
    # An argument name ends with "=": do not add a space after it.
    if [[ ${#COMPREPLY[@]} -eq 1 && ${COMPREPLY[0]} == *= ]]; then
        compopt -o nospace 2>/dev/null
    fi
}
complete -o default -F _backscratcher_complete backscratcher
