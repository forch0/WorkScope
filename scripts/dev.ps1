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
    "itest"     { docker run --rm --network workscope-golang_default `
                    -v "$root/backend:/src" -v workscope-gomodcache:/go/pkg/mod `
                    -v workscope-gobuildcache:/root/.cache/go-build -w /src `
                    -e "INTEGRATION_DATABASE_URL=postgres://workscope:workscope_dev_password@postgres:5432/postgres?sslmode=disable" `
                    golang:1.26-alpine go test -tags=integration -v ./services/api/cmd/api/ ./services/ingestion/internal/pipeline/ }
    "test-docker" { docker run --rm -v "$root/backend:/src" -v workscope-gomodcache:/go/pkg/mod `
                    -v workscope-gobuildcache:/root/.cache/go-build -w /src `
                    golang:1.26-alpine go test ./... }
    "vet-docker" { docker run --rm -v "$root/backend:/src" -v workscope-gomodcache:/go/pkg/mod `
                    -v workscope-gobuildcache:/root/.cache/go-build -w /src `
                    golang:1.26-alpine go vet ./... }
    "openapi"   { Write-Output "docs/api/openapi.yaml" }
    "fdev"      { Set-Location frontend; npm run dev }
    "fbuild"    { Set-Location frontend; npm run build }
    "ftest"     { Set-Location frontend; npm test }
    default {
        Write-Output "commands: dev, dev-build, down, psql, seed, test, itest, test-docker, vet-docker, vet, build, lint, openapi, fdev, fbuild, ftest"
    }
}
