$ErrorActionPreference = "Stop"

$SpeckeepBin = $env:SPECKEEP_BIN
if (-not [string]::IsNullOrWhiteSpace($SpeckeepBin)) {
  $configuredCommand = Get-Command -Name $SpeckeepBin -ErrorAction SilentlyContinue
  if ($null -ne $configuredCommand) {
    & $SpeckeepBin @args
    exit $LASTEXITCODE
  }
  if (Test-Path -LiteralPath $SpeckeepBin -PathType Leaf) {
    & $SpeckeepBin @args
    exit $LASTEXITCODE
  }
  Write-Error "SPECKEEP_BIN is set but could not be resolved: $SpeckeepBin. Set SPECKEEP_BIN to an executable path or command name, or add speckeep to PATH."
  exit 1
}

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent (Split-Path -Parent $ScriptDir)
$ProjectBin = Join-Path $RootDir ".speckeep/bin/speckeep.exe"
if (-not (Test-Path -LiteralPath $ProjectBin -PathType Leaf)) {
  $ProjectBin = Join-Path $RootDir ".speckeep/bin/speckeep"
}
if (Test-Path -LiteralPath $ProjectBin -PathType Leaf) {
  & $ProjectBin @args
  exit $LASTEXITCODE
}

$defaultCommand = Get-Command -Name "speckeep" -ErrorAction SilentlyContinue
if ($null -ne $defaultCommand) {
  & speckeep @args
  exit $LASTEXITCODE
}

Write-Error "speckeep CLI not found. Set SPECKEEP_BIN to an executable path or add speckeep to PATH."
exit 1
