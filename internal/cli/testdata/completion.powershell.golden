# PowerShell completion for backscratcher. Load it with:
#   backscratcher completion powershell | Out-String | Invoke-Expression
# The candidates come from "backscratcher __complete"; this script only passes the words on.
Register-ArgumentCompleter -Native -CommandName backscratcher, backscratcher.exe -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $words = @($commandAst.CommandElements | Select-Object -Skip 1 | ForEach-Object {
        if ($_ -is [System.Management.Automation.Language.StringConstantExpressionAst]) { $_.Value } else { $_.ToString() }
    })
    # The word being completed is not among the preceding words.
    if ($wordToComplete -ne '' -and $words.Count -gt 0) {
        if ($words.Count -gt 1) { $words = @($words[0..($words.Count - 2)]) } else { $words = @() }
    }
    $candidates = @(& backscratcher __complete "--cur=$wordToComplete" @words 2>$null)
    foreach ($c in $candidates) {
        if ($c) { [System.Management.Automation.CompletionResult]::new($c, $c, 'ParameterValue', $c) }
    }
}
