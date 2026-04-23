.PHONY: run worker migrate test docker-up docker-down build

run:
	go run ./cmd/server

worker:
	go run ./cmd/worker

migrate:
	@for f in migrations/*.sql; do \
		echo "Applying $$f..."; \
		psql "$(DATABASE_URL)" -f "$$f"; \
	done

DATABASE_URL ?= postgres://cqrs:cqrs@localhost:5432/cqrs?sslmode=disable

test:
	go test ./...

docker-up:
	docker compose up -d

docker-down:
	docker compose down

build:
	go build -o bin/server ./cmd/server
	go build -o bin/worker ./cmd/worker
