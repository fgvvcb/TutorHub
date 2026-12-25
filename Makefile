.PHONY: up down logs run-identity fmt

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

run-identity:
	cd services/identity && go run ./cmd/identity

fmt:
	cd services/identity && go fmt ./...