.PHONY: up down logs run-identity run-tutor fmt build \
	db-up infra-up db-shell tutor-db-shell migrate-up redis-shell

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

db-up:
	docker compose up -d --wait postgres-identity postgres-tutor

infra-up:
	docker compose up -d --wait postgres-identity postgres-tutor redis

db-shell:
	docker compose exec postgres-identity sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

tutor-db-shell:
	docker compose exec postgres-tutor sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

redis-shell:
	docker compose exec redis redis-cli

migrate-up:
	docker compose run --rm migrate-identity
	docker compose run --rm migrate-tutor

run-identity:
	set -a; . ./.env; set +a; \
	export HTTP_PORT="$${IDENTITY_PORT:-8080}"; \
	go -C services/identity run ./cmd/identity

run-tutor:
	@set -a; . ./.env; set +a; \
	env -i \
		PATH="$$PATH" \
		HOME="$$HOME" \
		HTTP_PORT="$${TUTOR_PORT:-8081}" \
		POSTGRES_HOST="$$TUTOR_POSTGRES_HOST" \
		POSTGRES_PORT="$$TUTOR_POSTGRES_PORT" \
		POSTGRES_USER="$$TUTOR_POSTGRES_USER" \
		POSTGRES_PASSWORD="$$TUTOR_POSTGRES_PASSWORD" \
		POSTGRES_DB="$$TUTOR_POSTGRES_DB" \
		POSTGRES_SSLMODE="disable" \
		JWT_VERIFY_KEYS="$$JWT_VERIFY_KEYS" \
		go -C services/tutor run ./cmd/tutor

fmt:
	go -C services/identity fmt ./...
	go -C services/tutor fmt ./...

build:
	go -C services/identity build ./...
	go -C services/tutor build ./...