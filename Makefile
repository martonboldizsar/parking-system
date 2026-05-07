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

## Seed admin user (requires DB to be running)
seed:
	docker compose exec db psql -U postgres -d parking \
		-c "INSERT INTO users (id, email, password_hash, role, created_at, updated_at) \
		    VALUES (gen_random_uuid(), 'admin@example.com', \
		           '\$$2a\$$10\$$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LkdREezYle6', \
		           'admin', now(), now()) \
		    ON CONFLICT (email) DO NOTHING;"
