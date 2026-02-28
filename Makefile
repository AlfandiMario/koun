.PHONY: generate build run migrate seed sqlc templ tailwind dev

# Generate all code (sqlc + templ)
generate: sqlc templ

# sqlc generate
sqlc:
	sqlc generate

# templ generate
templ:
	templ generate

# Build binary
build: generate
	go build -o bin/koun ./cmd/server

# Run server
run: build
	./bin/koun

# Run DB migration (apply schemas)
migrate:
	@echo "Applying schemas to database..."
	PGPASSWORD=$(DB_1_PASSWORD) psql -h $(DB_1_HOST) -p $(DB_1_PORT) -U $(DB_1_USER) -d $(DB_1_NAME) -f db/schemas/000_utility.sql
	PGPASSWORD=$(DB_1_PASSWORD) psql -h $(DB_1_HOST) -p $(DB_1_PORT) -U $(DB_1_USER) -d $(DB_1_NAME) -f db/schemas/001_init.sql
	@echo "Migration complete."

# Seed default data
seed:
	PGPASSWORD=$(DB_1_PASSWORD) psql -h $(DB_1_HOST) -p $(DB_1_PORT) -U $(DB_1_USER) -d $(DB_1_NAME) -f db/schemas/002_seed.sql

# Tailwind CSS build
tailwind:
	npx @tailwindcss/cli -i cmd/server/static/css/input.css -o cmd/server/static/css/app.css --minify

# Tailwind watch
tailwind-watch:
	npx @tailwindcss/cli -i cmd/server/static/css/input.css -o cmd/server/static/css/app.css --watch

# Dev: run with air (hot reload)
dev:
	air

# Load .env for make targets
include .env
export
