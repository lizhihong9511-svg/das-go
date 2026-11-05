param(
    [ValidateSet('all', 'das-config-server', 'das-basic-server', 'das-dispatch-server', 'das-graph-server', 'das-fault-server', 'das-forecast-server')]
    [string]$Service = 'all',
    [string]$OutputDir = 'output/i18n-catalogs',
    [string]$BuildRevision = '',
    [switch]$Check
)
$ErrorActionPreference = 'Stop'
$taskRoot = Split-Path -Parent $PSScriptRoot
Push-Location -LiteralPath $taskRoot
try {
    $taskArgs = @('run', './tools/i18n-catalog', '-root', '.', '-update', '-output-dir', $OutputDir)
    if ($BuildRevision) { $taskArgs += @('-build-revision', $BuildRevision) }
    if ($Check) { $taskArgs += '-check' }
    if ($Service -eq 'all') { $taskArgs += '-all-services' } else { $taskArgs += @('-service', $Service) }
    & go @taskArgs
    if ($LASTEXITCODE -ne 0) { throw "Catalog update/check failed with exit code $LASTEXITCODE." }
} finally {
    Pop-Location
}
