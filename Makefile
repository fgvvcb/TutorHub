.PHONY: up down logs run-identity fmt db-up db-shell migrate-up

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

db-up:
	docker compose up -d --wait postgres-identity

db-shell:
	docker compose exec postgres-identity sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

migrate-up:
	docker compose run --rm migrate-identity

run-identity:
	set -a; . ./.env; set +a; \
	export HTTP_PORT="$${IDENTITY_PORT:-8080}"; \
	cd services/identity && go run ./cmd/identity

fmt:
	cd services/identity && go fmt ./...