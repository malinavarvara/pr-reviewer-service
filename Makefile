# Variables
COMPOSE ?= docker compose
DB_NAME ?= pr_reviewer
DB_USER ?= reviewer
DB_PASSWORD ?= secret
DB_PORT ?= 5432
CONTAINER_NAME ?= pr-reviewer-db
MIGRATION_PATH ?= db/migration

# Docker commands
build:
	$(COMPOSE) build

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f app

test:
	$(COMPOSE) run --rm tests

# Database operations
psql:
	docker exec -it $(CONTAINER_NAME) psql -U $(DB_USER) -d $(DB_NAME)

migrateup:
	docker exec -i $(CONTAINER_NAME) psql -U $(DB_USER) -d $(DB_NAME) < $(MIGRATION_PATH)/000001_init_schema.up.sql

migratedown:
	docker exec -i $(CONTAINER_NAME) psql -U $(DB_USER) -d $(DB_NAME) < $(MIGRATION_PATH)/000001_init_schema.down.sql

# Development
dev:
	$(COMPOSE) up --build

clean:
	$(COMPOSE) down -v
	docker system prune -f

.PHONY: build up down logs test psql migrateup migratedown dev clean
