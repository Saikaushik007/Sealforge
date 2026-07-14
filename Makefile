.PHONY: up down test build logs

## Start Postgres + orchestrator
up:
	docker-compose up -d

## Stop all services
down:
	docker-compose down

## Run all orchestrator unit tests (no Docker or GitHub needed)
test:
	cd orchestrator && go test ./... -v

## Build the orchestrator binary locally
build:
	cd orchestrator && go build -o bin/orchestrator ./cmd/main.go

## Tail orchestrator logs
logs:
	docker-compose logs -f orchestrator

## Open a psql shell into the local Postgres
db:
	docker exec -it sealforge-postgres-1 psql -U secureci -d secureci

## Download Go dependencies
deps:
	cd orchestrator && go mod download && go mod tidy
