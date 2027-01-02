.PHONY: up down logs run-identity run-tutor run-booking fmt build \
	db-up infra-up db-shell tutor-db-shell booking-db-shell \
	migrate-up redis-shell

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

db-up:
	docker compose up -d --wait postgres-identity postgres-tutor postgres-booking postgres-notification

infra-up:
	docker compose up -d --wait postgres-identity postgres-tutor postgres-booking postgres-notification redis mailpit
	$(MAKE) kafka-up

db-shell:
	docker compose exec postgres-identity sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

tutor-db-shell:
	docker compose exec postgres-tutor sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

booking-db-shell:
	docker compose exec postgres-booking sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

redis-shell:
	docker compose exec redis redis-cli

migrate-up:
	docker compose run --rm migrate-identity
	docker compose run --rm migrate-tutor
	docker compose run --rm migrate-booking
	docker compose run --rm migrate-notification

run-identity:
	@set -a; . ./.env; set +a; \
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
		REDIS_HOST="$${REDIS_HOST:-localhost}" \
		REDIS_PORT="$${REDIS_PORT:-6380}" \
		REDIS_PASSWORD="$$REDIS_PASSWORD" \
		REDIS_DB="$${REDIS_DB:-0}" \
		TUTOR_PROFILE_CACHE_TTL="$${TUTOR_PROFILE_CACHE_TTL:-10m}" \
		TUTOR_SEARCH_CACHE_TTL="$${TUTOR_SEARCH_CACHE_TTL:-60s}" \
		go -C services/tutor run ./cmd/tutor

run-booking:
	@set -a; . ./.env; set +a; \
	env -i \
		PATH="$$PATH" \
		HOME="$$HOME" \
		HTTP_PORT="$${BOOKING_PORT:-8082}" \
		POSTGRES_HOST="$$BOOKING_POSTGRES_HOST" \
		POSTGRES_PORT="$$BOOKING_POSTGRES_PORT" \
		POSTGRES_USER="$$BOOKING_POSTGRES_USER" \
		POSTGRES_PASSWORD="$$BOOKING_POSTGRES_PASSWORD" \
		POSTGRES_DB="$$BOOKING_POSTGRES_DB" \
		POSTGRES_SSLMODE="disable" \
		JWT_VERIFY_KEYS="$$JWT_VERIFY_KEYS" \
		TUTOR_URL="$${TUTOR_URL:-http://localhost:8081}" \
		KAFKA_BROKERS="127.0.0.1:$${KAFKA_PORT:-19092}" \
		BOOKING_PENDING_TTL="$${BOOKING_PENDING_TTL:-24h}" \
		BOOKING_MIN_LEAD="$${BOOKING_MIN_LEAD:-2h}" \
		BOOKING_RATE_LIMIT="$${BOOKING_RATE_LIMIT:-60}" \
		go -C services/booking run ./cmd/booking

fmt:
	go -C services/identity fmt ./...
	go -C services/tutor fmt ./...
	go -C services/booking fmt ./...
	go -C services/notification fmt ./...

build:
	go -C services/identity build ./...
	go -C services/tutor build ./...
	go -C services/booking build ./...
	go -C services/notification build ./...

.PHONY: kafka-up kafka-topics kafka-events

kafka-up:
	docker compose up -d --wait kafka
	docker compose run --rm --no-deps kafka-init

kafka-topics:
	docker compose exec kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:29092 --list

kafka-events:
	docker compose exec kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server kafka:29092 --topic tutorhub.booking.events.v1 --from-beginning --property print.key=true

.PHONY: notification-up notification-db-shell run-notification

notification-up:
	docker compose up -d --build notification mailpit

notification-db-shell:
	docker compose exec postgres-notification sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

run-notification:
	@set -a; . ./.env; set +a; \
	env -i PATH="$$PATH" HOME="$$HOME" \
	HTTP_PORT="$${NOTIFICATION_PORT:-8083}" \
	POSTGRES_HOST="$${NOTIFICATION_POSTGRES_HOST:-127.0.0.1}" \
	POSTGRES_PORT="$${NOTIFICATION_POSTGRES_PORT:-5436}" \
	POSTGRES_USER="$${NOTIFICATION_POSTGRES_USER:-notification}" \
	POSTGRES_PASSWORD="$${NOTIFICATION_POSTGRES_PASSWORD:?Set NOTIFICATION_POSTGRES_PASSWORD}" \
	POSTGRES_DB="$${NOTIFICATION_POSTGRES_DB:-notification_db}" \
	POSTGRES_SSLMODE="disable" \
	go -C services/notification run ./cmd/notification
