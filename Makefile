#Variables
DOCKER_COMPOSE=docker-compose

.PHONY:dev stop logs db-check clean

## up: Start entire infrastructure in the background
up:
	@echo "🚀 Starting Url Shortener Service"
	${DOCKER_COMPOSE} up -d

## dev: Rebuild and start the app (Use this whenever you change code)
dev:
	@echo "🛠️ Rebuilding and restarting..."
	$(DOCKER_COMPOSE) up -d --build
	@$(MAKE) logs

## stop: Stop all containers
stop:
	@echo "🛑 Stopping everything..."
	$(DOCKER_COMPOSE) down

## logs: Tail the application logs
logs:
	$(DOCKER_COMPOSE) logs -f app


## clean: Wipe everything including database data
clean:
	@echo "⚠️ Wiping all data and containers..."
	$(DOCKER_COMPOSE) down -v --remove-orphans