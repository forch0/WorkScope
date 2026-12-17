.PHONY: dev dev-build down psql seed test lint vet build migrate-up migrate-down openapi

MIGRATE_IMG  := migrate/migrate:latest
MIGRATE_URL  := postgres://workscope:workscope_dev_password@postgres:5432/workscope?sslmode=disable
MIGRATE_PATH := /migrations
NETWORK      := workscope-golang_default

# Docker-first targets (no local Go needed)
dev:          ## Start postgres + api + ingestion
	docker compose up

dev-build:    ## Rebuild images and start
	docker compose up --build

down:         ## Stop all services
	docker compose down

psql:         ## Open psql in the postgres container
	docker compose exec postgres psql -U workscope -d workscope

seed:         ## Seed demo org, users, departments, teams (idempotent)
	docker compose exec api /bin/api seed

test-integration: ## Run integration tests against compose postgres
	docker run --rm --network $(NETWORK) \
		-v "$(CURDIR)/backend:/src" -v workscope-gomodcache:/go/pkg/mod \
		-v workscope-gobuildcache:/root/.cache/go-build -w /src \
		-e "INTEGRATION_DATABASE_URL=postgres://workscope:workscope_dev_password@postgres:5432/postgres?sslmode=disable" \
		golang:1.26-alpine go test -tags=integration -v ./services/api/cmd/api/ ./services/ingestion/internal/pipeline/

test-docker:  ## Unit tests in-container (no local Go needed)
	docker run --rm -v "$(CURDIR)/backend:/src" -v workscope-gomodcache:/go/pkg/mod \
		-v workscope-gobuildcache:/root/.cache/go-build -w /src \
		golang:1.26-alpine go test ./...

eval-ai:      ## AI eval suite: golden dataset against compose postgres
	docker run --rm --network $(NETWORK) \
		-v "$(CURDIR)/backend:/src" -v workscope-gomodcache:/go/pkg/mod \
		-v workscope-gobuildcache:/root/.cache/go-build -w /src \
		-e "DATABASE_URL=postgres://workscope:workscope_dev_password@postgres:5432/workscope?sslmode=disable" \
		golang:1.26-alpine go test -tags=evaluation -v ./ai/evaluation/

test-perf:    ## Performance pack (§14.5) against compose postgres
	docker run --rm --network $(NETWORK) \
		-v "$(CURDIR)/backend:/src" -v workscope-gomodcache:/go/pkg/mod \
		-v workscope-gobuildcache:/root/.cache/go-build -w /src \
		-e "INTEGRATION_DATABASE_URL=postgres://workscope:workscope_dev_password@postgres:5432/postgres?sslmode=disable" \
		golang:1.26-alpine go test -tags=perf -v ./services/api/cmd/api/

e2e:          ## Full §14.3 sequence against the running stack
	python scripts/e2e.py

dataset:      ## Regenerate docs/datasets demo CSVs + fixture SQL
	python scripts/gen_demo_dataset.py

vuln:         ## Dependency vulnerability scan (govulncheck)
	docker run --rm -v "$(CURDIR)/backend:/src" -v workscope-gomodcache:/go/pkg/mod \
		-w /src golang:1.26-alpine \
		sh -c "go install golang.org/x/vuln/cmd/govulncheck@latest && govulncheck ./..."

metrics:      ## Print Prometheus endpoints
	@echo "api:       http://localhost:8080/metrics"
	@echo "worker:    ingestion:8090/metrics (inside compose network)"
	@echo "prometheus: http://localhost:9090"
	@echo "grafana:    http://localhost:3300 (admin / \$$GRAFANA_ADMIN_PASSWORD or workscope-dev)"

vet-docker:   ## go vet in-container
	docker run --rm -v "$(CURDIR)/backend:/src" -v workscope-gomodcache:/go/pkg/mod \
		-v workscope-gobuildcache:/root/.cache/go-build -w /src \
		golang:1.26-alpine go vet ./...

migrate-up:   ## Apply all pending migrations (runs at api startup anyway)
	docker run --rm -v "$(CURDIR)/backend/services/api/migrations:$(MIGRATE_PATH)" \
		--network $(NETWORK) $(MIGRATE_IMG) -path=$(MIGRATE_PATH) -database "$(MIGRATE_URL)" up

migrate-down: ## Roll back the last migration
	docker run --rm -v "$(CURDIR)/backend/services/api/migrations:$(MIGRATE_PATH)" \
		--network $(NETWORK) $(MIGRATE_IMG) -path=$(MIGRATE_PATH) -database "$(MIGRATE_URL)" down 1

# Local targets (require Go toolchain)
test:
	cd backend && go test ./...

lint:
	cd backend && golangci-lint run ./...

vet:
	cd backend && go vet ./...

build:
	cd backend && go build ./...

openapi:      ## Print the API spec path
	@echo docs/api/openapi.yaml

# --- frontend (local Node required) ---
fdev:         ## Start the Vite dev server (proxy /api -> :8080)
	cd frontend && npm run dev

fbuild:       ## Typecheck + production build
	cd frontend && npm run build

ftest:        ## Frontend unit tests (Vitest)
	cd frontend && npm test
