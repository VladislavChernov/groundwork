[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)] [string] $Repository,
    [Parameter(Mandatory = $true)] [int] $PullRequest,
    [Parameter(Mandatory = $true)] [string] $Sha,
    [string] $Workflow = "verify",
    [int] $PollSeconds = 20,
    [int] $TimeoutMinutes = 30,
    [string] $LogDirectory
)

$ErrorActionPreference = "Stop"
$apiRoot = "https://api.github.com/repos/$Repository"

function Get-GitHubToken {
    $input = "protocol=https`nhost=github.com`n`n"
    $credential = $input | git credential fill
    $line = $credential | Where-Object { $_ -like "password=*" } | Select-Object -First 1
    if (-not $line) {
        throw "GitHub credential is unavailable"
    }
    return $line.Substring(9)
}

$token = Get-GitHubToken
$headers = @{
    Authorization = "Bearer $token"
    Accept        = "application/vnd.github+json"
    "X-GitHub-Api-Version" = "2022-11-28"
}

function Invoke-GitHubGet([string] $Path) {
    return Invoke-RestMethod -Uri "$apiRoot$Path" -Headers $headers
}

$requiredJobs = @(
    "gofmt",
    "build, vet, test",
    "self-check",
    "cross-compile linux/amd64",
    "cross-compile linux/arm64",
    "cross-compile windows/amd64",
    "cross-compile darwin/arm64"
)

$pullRequestData = Invoke-GitHubGet "/pulls/$PullRequest"
if ($Sha -notmatch "^[0-9a-fA-F]{7,40}$") {
    throw "SHA must be a hexadecimal commit prefix of at least 7 characters"
}
if (-not $pullRequestData.head.sha.StartsWith($Sha, [System.StringComparison]::OrdinalIgnoreCase)) {
    throw "pull request head $($pullRequestData.head.sha) does not match requested SHA $Sha"
}
$Sha = $pullRequestData.head.sha

$discoveryDeadline = (Get-Date).AddMinutes($TimeoutMinutes)
$run = $null
while ((Get-Date) -lt $discoveryDeadline -and -not $run) {
    $runs = Invoke-GitHubGet "/actions/runs?per_page=100"
    $run = @($runs.workflow_runs | Where-Object {
        $_.name -eq $Workflow -and $_.head_sha -eq $Sha -and
        $_.event -eq "pull_request"
    } | Sort-Object updated_at -Descending | Select-Object -First 1)
    if (-not $run) {
        Start-Sleep -Seconds $PollSeconds
    }
}
if (-not $run) {
    [pscustomobject]@{ state = "timeout"; sha = $Sha; workflow = $Workflow; message = "pull_request workflow run was not discovered before timeout" } | ConvertTo-Json -Depth 5
    exit 2
}

$run = $run[0]
$jobsDeadline = (Get-Date).AddMinutes($TimeoutMinutes)
$jobs = @()
while ((Get-Date) -lt $jobsDeadline) {
    $jobs = @(Invoke-GitHubGet "/actions/runs/$($run.id)/jobs?per_page=100").jobs
    $missing = @($requiredJobs | Where-Object { $_ -notin @($jobs.name) })
    if ($missing.Count -eq 0) { break }
    Start-Sleep -Seconds $PollSeconds
}

$jobResults = @($requiredJobs | ForEach-Object {
    $job = $jobs | Where-Object name -eq $_ | Select-Object -First 1
    if ($job) {
        [pscustomobject]@{ name = $_; status = $job.status; conclusion = $job.conclusion; url = $job.html_url; log_url = "$apiRoot/actions/jobs/$($job.id)/logs" }
    } else {
        [pscustomobject]@{ name = $_; status = "missing"; conclusion = $null; url = $null; log_url = $null }
    }
})

$unfinished = @($jobResults | Where-Object { $_.status -ne "completed" })
$failed = @($jobResults | Where-Object { $_.conclusion -ne "success" })
$state = if ($unfinished.Count -gt 0) { "timeout" } elseif ($failed.Count -gt 0) { "failure" } else { "success" }

if ($LogDirectory -and $failed.Count -gt 0) {
    New-Item -ItemType Directory -Force -Path $LogDirectory | Out-Null
    foreach ($job in $failed | Where-Object { $_.log_url }) {
        $safeName = ($job.name -replace "[^A-Za-z0-9._-]", "_")
        Invoke-WebRequest -Uri $job.log_url -Headers $headers -OutFile (Join-Path $LogDirectory "$safeName.zip") | Out-Null
    }
}

[pscustomobject]@{
    state = $state
    repository = $Repository
    pull_request = $PullRequest
    sha = $Sha
    workflow = $Workflow
    event = $run.event
    run_id = $run.id
    run_url = $run.html_url
    jobs = $jobResults
} | ConvertTo-Json -Depth 6

if ($state -ne "success") { exit 1 }
