[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
git config core.hooksPath .githooks
Write-Host "Installed repository hooks: core.hooksPath=.githooks"
Write-Host "pre-push starts the CI watcher in the background (GROUNDWORK_CI_WATCH=never skips it)."
Write-Host "Reports are written to .git/ci-watch/; /ci-watch remains the synchronous merge gate."
