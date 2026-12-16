# fish completion for backscratcher. Save it with:
#   backscratcher completion fish > ~/.config/fish/completions/backscratcher.fish
# The candidates come from "backscratcher __complete"; this script only passes the words on.
function __backscratcher_complete
    set -l words (commandline -opc)
    set -e words[1]
    backscratcher __complete "--cur="(commandline -ct) $words 2>/dev/null
end
complete -c backscratcher -a '(__backscratcher_complete)'
