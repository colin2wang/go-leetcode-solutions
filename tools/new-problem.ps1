param(
    [int]$Number = 0,
    [string]$Name = ''
)

# Creates a test file in ../problems from problem-template.txt.
# Usage: .\tools\new-problem.ps1 [-Number 1 -Name two-sum]  (prompts when omitted)

$ErrorActionPreference = 'Stop'

try {
    $toolsDir     = Split-Path -Parent $MyInvocation.MyCommand.Path
    $problemsDir  = Join-Path (Split-Path -Parent $toolsDir) 'problems'
    $templatePath = Join-Path $toolsDir 'problem-template.txt'

    if ($Number -le 0) {
        $raw = (Read-Host 'Input problem number').Trim()
        if ($raw -notmatch '^\d+$' -or [int]$raw -le 0) {
            throw "Invalid problem number: '$raw'"
        }
        $Number = [int]$raw
    }

    if (-not $Name) {
        $Name = (Read-Host 'Input problem name').Trim()
    }
    $Name = $Name.Trim()
    if (-not $Name) {
        throw 'Problem name is empty'
    }
    if ($Name -match '[/\\:*?"<>|]') {
        throw "Problem name contains invalid file name characters: '$Name'"
    }

    $fileName = Join-Path $problemsDir ('{0:d4}-{1}_test.go' -f $Number, $Name)
    if (Test-Path -LiteralPath $fileName) {
        throw "File already exists: $fileName"
    }

    $content = Get-Content -LiteralPath $templatePath -Raw

    if (-not (Test-Path -LiteralPath $problemsDir)) {
        New-Item -ItemType Directory -Path $problemsDir | Out-Null
    }
    [System.IO.File]::WriteAllText($fileName, $content, [System.Text.UTF8Encoding]::new($false))

    Write-Host "Created $fileName"
} catch {
    Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}
