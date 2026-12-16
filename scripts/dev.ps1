# WorkScope dev helpers for Windows (Makefile equivalent).
# Usage: ./scripts/dev.ps1 <command>
param([Parameter(Position=0)][string]$Command = "dev")

$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

switch ($Command) {
    "dev"       { docker compose up }
    "dev-build" { docker compose up --build }
    "down"      { docker compose down }
    "psql"      { docker compose exec postgres psql -U workscope -d workscope }
    "seed"      { docker compose exec api /bin/api seed }
    "lint"      { Set-Location backend; golangci-lint run ./... }
    "test"      { Set-Location backend; go test ./... }
    "vet"       { Set-Location backend; go vet ./... }
    "build"     { Set-Location backend; go build ./... }
    "openapi"   { Write-Output "docs/api/openapi.yaml" }
    default {
        Write-Output "commands: dev, dev-build, down, psql, seed, test, vet, build, lint, openapi"
    }
}
