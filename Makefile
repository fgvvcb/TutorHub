.PHONY: up down logs run-identity fmt build \
	db-up infra-up db-shell migrate-up redis-shell

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

db-up:
	docker compose up -d --wait postgres-identity

infra-up:
	docker compose up -d --wait postgres-identity redis

db-shell:
	docker compose exec postgres-identity sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

redis-shell:
	docker compose exec redis redis-cli

migrate-up:
	docker compose run --rm migrate-identity

run-identity:
	set -a; . ./.env; set +a; \
	export HTTP_PORT="$${IDENTITY_PORT:-8080}"; \
	cd services/identity && go run ./cmd/identity

fmt:
	cd services/identity && go fmt ./...

build:
	cd services/identity && go build ./...