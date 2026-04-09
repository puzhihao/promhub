$ErrorActionPreference = "Stop"

function Require-Command {
    param(
        [string]$Name
    )

    $cmd = Get-Command $Name -ErrorAction SilentlyContinue
    if (-not $cmd) {
        throw "command not found: $Name"
    }
    return $cmd.Source
}

$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot

$go = Require-Command "go"
$gofmt = Require-Command "gofmt"
$swag = Require-Command "swag"

Write-Host "Using go: $go"
Write-Host "Using gofmt: $gofmt"
Write-Host "Using swag: $swag"

& $swag init -g cmd/main.go -o docs
& $gofmt -w cmd/main.go api/server/router/*.go pkg/types/request.go
& $go build ./...

Write-Host "Swagger docs regenerated successfully."
