.PHONY: up down logs

up:
	@echo "Starting up services..."
	@docker compose up --build -d

down:
	@echo "Stopping services..."
	@docker compose down

logs:
	@echo "Tailing logs for sso service..."
	@docker compose logs -f sso
