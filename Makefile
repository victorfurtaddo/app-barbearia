SHELL := /bin/sh

.PHONY: api web up down migrate migrate-down sqlc test

api:
	cd apps/api && go run ./cmd/api

web:
	cd apps/web && npm run dev

up:
	docker compose up --build

down:
	docker compose down

migrate:
	cd apps/api && goose -dir db/migrations postgres "$$DATABASE_URL" up

migrate-down:
	cd apps/api && goose -dir db/migrations postgres "$$DATABASE_URL" down

sqlc:
	cd apps/api && sqlc generate

test:
	cd apps/api && go test ./...

