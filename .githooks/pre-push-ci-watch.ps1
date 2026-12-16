[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)] [string] $RemoteName,
    [Parameter(Mandatory = $true)] [string] $RefsFile,
    [Parameter(Mandatory = $true)] [string] $ReportDirectory,
    [int] $WaitForHeadSeconds = 300,
    [int] $TimeoutMinutes = 60
)

$ErrorActionPreference = "Stop"

function Get-GitHubToken {
    $credentialInput = "protocol=https`nhost=github.com`n`n"
    $credential = $credentialInput | git credential fill
    $line = $credential | Where-Object { $_ -like "password=*" } | Select-Object -First 1
    if (-not $line) { throw "GitHub credential is unavailable" }
    return $line.Substring(9)
}

function Get-RepositorySlug([string] $url) {
    if ($url -match "github\.com[:/]([^/]+)/([^/]+?)(?:\.git)?$") {
        return "$($Matches[1])/$($Matches[2])"
    }
    throw "remote URL is not a GitHub repository: $url"
}

$remoteUrl = git config --get "remote.$RemoteName.url"
if (-not $remoteUrl) { throw "remote URL is unavailable for $RemoteName" }
$repository = Get-RepositorySlug $remoteUrl
$token = Get-GitHubToken
$headers = @{
    Authorization          = "Bearer $token"
    Accept                 = "application/vnd.github+json"
    "X-GitHub-Api-Version" = "2022-11-28"
}

$watcher = Join-Path (Split-Path $PSScriptRoot -Parent) "scripts\ci-watch.ps1"
$powershell = if (Get-Command pwsh -ErrorAction SilentlyContinue) { "pwsh" } else { "powershell" }
$owner = $repository.Split('/')[0]
$failed = $false

foreach ($line in Get-Content -LiteralPath $RefsFile) {
    $parts = $line -split "\s+"
    if ($parts.Count -lt 4) { continue }
    $localSha, $remoteRef = $parts[1], $parts[2]
    if ($localSha -match "^0+$" -or $remoteRef -notlike "refs/heads/*") { continue }

    $branch = $remoteRef.Substring("refs/heads/".Length)
    $head = [Uri]::EscapeDataString("$owner`:$branch")
    $pulls = Invoke-RestMethod -Uri "https://api.github.com/repos/$repository/pulls?state=open&head=$head&per_page=20" -Headers $headers
    if (@($pulls).Count -eq 0) {
        Write-Host "No open PR for $branch; CI watcher skipped."
        Write-Host "Create the PR and run /ci-watch, or push again once the PR exists."
        continue
    }
    if (@($pulls).Count -gt 1) {
        Write-Error "More than one open PR matches $branch; CI watcher is ambiguous"
        $failed = $true
        continue
    }

    $pr = @($pulls)[0]
    $shortSha = $localSha.Substring(0, 12)
    $reportPath = Join-Path $ReportDirectory "$($pr.number)-$shortSha.json"
    Write-Host "Watching CI for PR #$($pr.number), SHA $localSha"
    & $powershell -NoProfile -ExecutionPolicy Bypass -File $watcher `
        -Repository $repository `
        -PullRequest $pr.number `
        -Sha $localSha `
        -WaitForHeadSeconds $WaitForHeadSeconds `
        -TimeoutMinutes $TimeoutMinutes `
        -ReportPath $reportPath
    if ($LASTEXITCODE -ne 0) { $failed = $true }
}

Remove-Item -LiteralPath $RefsFile -ErrorAction SilentlyContinue
if ($failed) { exit 1 }
