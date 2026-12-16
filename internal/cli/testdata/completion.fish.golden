# fish completion for backscratcher. Save it with:
#   backscratcher completion fish > ~/.config/fish/completions/backscratcher.fish
# The candidates come from "backscratcher __complete"; this script only passes the words on.
function __backscratcher_complete
    set -l words (commandline -opc)
    set -e words[1]
    set -l out (backscratcher __complete "--cur="(commandline -ct) $words 2>/dev/null)
    # File names only when there are no candidates (as with "complete -o default" in bash).
    if test (count $out) -gt 0
        printf '%s\n' $out
    else
        __fish_complete_path (commandline -ct)
    end
end
complete -c backscratcher -f -a '(__backscratcher_complete)'
