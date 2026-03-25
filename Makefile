.PHONY: up down restart build logs ps shell-app shell-db clean help

# Main variables
DOCKER_COMPOSE = docker compose

help:
	@echo "Available commands:"
	@echo "  make up          - Start all containers in background"
	@echo "  make down        - Stop and remove all containers"
	@echo "  make restart     - Restart the project"
	@echo "  make build       - Build/rebuild images"
	@echo "  make logs        - View logs from all containers in real-time"
	@echo "  make ps          - List running containers"
	@echo "  make shell-app   - Open shell in the app container"
	@echo "  make shell-db    - Open psql in the database container"
	@echo "  make clean       - Remove containers and volumes (WARNING: deletes DB data!)"

up:
	$(DOCKER_COMPOSE) up -d

down:
	$(DOCKER_COMPOSE) down

restart:
	$(DOCKER_COMPOSE) restart

build:
	$(DOCKER_COMPOSE) build

logs:
	$(DOCKER_COMPOSE) logs -f

ps:
	$(DOCKER_COMPOSE) ps

shell-app:
	$(DOCKER_COMPOSE) exec app sh

shell-db:
	$(DOCKER_COMPOSE) exec postgres psql -U ads_user -d ads_db

clean:
	$(DOCKER_COMPOSE) down -v
