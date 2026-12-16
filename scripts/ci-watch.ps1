[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)] [string] $Repository,
    [Parameter(Mandatory = $true)] [int] $PullRequest,
    [Parameter(Mandatory = $true)] [string] $Sha,
    [string] $Workflow = "verify",
    [int] $PollSeconds = 20,
    [int] $TimeoutMinutes = 60,
    [int] $WaitForHeadSeconds = 0,
    [string] $LogDirectory,
    [string] $ReportPath
)

$ErrorActionPreference = "Stop"
$apiRoot = "https://api.github.com/repos/$Repository"

function Get-GitHubToken {
    $credentialInput = "protocol=https`nhost=github.com`n`n"
    $credential = $credentialInput | git credential fill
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

function Out-Report($Report, [int] $ExitCode) {
    $json = $Report | ConvertTo-Json -Depth 6
    if ($ReportPath) {
        $reportDirectory = Split-Path -Parent $ReportPath
        if ($reportDirectory) { New-Item -ItemType Directory -Force -Path $reportDirectory | Out-Null }
        [IO.File]::WriteAllText($ReportPath, $json + "`n", (New-Object Text.UTF8Encoding($false)))
    }
    $json
    exit $ExitCode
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

if ($Sha -notmatch "^[0-9a-fA-F]{7,40}$") {
    throw "SHA must be a hexadecimal commit prefix of at least 7 characters"
}
$headDeadline = (Get-Date).AddSeconds($WaitForHeadSeconds)
while ($true) {
    $pullRequestData = Invoke-GitHubGet "/pulls/$PullRequest"
    if ($pullRequestData.head.sha.StartsWith($Sha, [System.StringComparison]::OrdinalIgnoreCase)) {
        $Sha = $pullRequestData.head.sha
        break
    }
    if ((Get-Date) -ge $headDeadline) {
        throw "pull request head $($pullRequestData.head.sha) does not match requested SHA $Sha"
    }
    Start-Sleep -Seconds $PollSeconds
}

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
    Out-Report ([pscustomobject]@{ state = "timeout"; sha = $Sha; workflow = $Workflow; message = "pull_request workflow run was not discovered before timeout" }) 2
}

$run = $run[0]
$jobsDeadline = (Get-Date).AddMinutes($TimeoutMinutes)
$jobs = @()
while ((Get-Date) -lt $jobsDeadline) {
    $currentRun = Invoke-GitHubGet "/actions/runs/$($run.id)"
    $jobs = @(Invoke-GitHubGet "/actions/runs/$($run.id)/jobs?per_page=100").jobs
    if ($currentRun.status -eq "completed") {
        $run = $currentRun
        break
    }
    $pending = @($requiredJobs | Where-Object {
        $job = $jobs | Where-Object name -eq $_ | Select-Object -First 1
        -not $job -or $job.status -ne "completed"
    })
    if ($pending.Count -eq 0) { break }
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
$state = if ($run.conclusion -eq "cancelled") { "cancelled" } elseif ($unfinished.Count -gt 0) { "timeout" } elseif ($failed.Count -gt 0) { "failure" } else { "success" }

if ($LogDirectory -and $failed.Count -gt 0) {
    New-Item -ItemType Directory -Force -Path $LogDirectory | Out-Null
    foreach ($job in $failed | Where-Object { $_.log_url }) {
        $safeName = ($job.name -replace "[^A-Za-z0-9._-]", "_")
        Invoke-WebRequest -Uri $job.log_url -Headers $headers -OutFile (Join-Path $LogDirectory "$safeName.zip") | Out-Null
    }
}

$report = [pscustomobject]@{
    state = $state
    repository = $Repository
    pull_request = $PullRequest
    branch = $pullRequestData.head.ref
    sha = $Sha
    workflow = $Workflow
    event = $run.event
    run_id = $run.id
    run_url = $run.html_url
    jobs = $jobResults
}

if ($state -ne "success") { Out-Report $report 1 }
Out-Report $report 0
