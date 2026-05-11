.PHONY: up build down reset logs logs-api logs-frontend logs-db \
        rebuild-api rebuild-frontend ps go-build go-vet seed

## Docker Compose
up:
	docker compose up -d

build:
	docker compose up -d --build

down:
	docker compose down

reset:
	docker compose down -v

logs:
	docker compose logs -f

logs-api:
	docker compose logs -f app

logs-frontend:
	docker compose logs -f frontend

logs-db:
	docker compose logs -f db

rebuild-api:
	docker compose up -d --build app

rebuild-frontend:
	docker compose up -d --build frontend

ps:
	docker compose ps

## Go
go-build:
	go build ./...

go-vet:
	go vet ./...

## Seed test users (requires DB to be running)
seed:
	DATABASE_URL="postgres://parking:parking@localhost:5432/parking?sslmode=disable" \
	JWT_SECRET="change-me-in-production" \
	go run ./cmd/parking/seed
