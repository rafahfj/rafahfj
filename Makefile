.PHONY: help build run test clean docker-up docker-down migrate-up migrate-down gen-keys

help:
	@echo "Available commands:"
	@echo "  make build        - Build the application"
	@echo "  make run          - Run the application"
	@echo "  make test         - Run tests"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-up    - Start Docker containers"
	@echo "  make docker-down  - Stop Docker containers"
	@echo "  make migrate-up   - Run database migrations"
	@echo "  make gen-keys     - Generate JWT RSA keys"

build:
	go build -o bin/server cmd/server/main.go

run:
	go run cmd/server/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/
	go clean

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f backend

migrate-up:
	@echo "Running migrations..."
	@for file in migrations/*.sql; do \
		echo "Executing $$file..."; \
		psql -h localhost -U laundryku_app -d laundryku -f $$file; \
	done

gen-keys:
	@echo "Generating JWT RSA keys..."
	@mkdir -p secrets
	@openssl genrsa -out secrets/jwt_private.pem 2048
	@openssl rsa -in secrets/jwt_private.pem -pubout -out secrets/jwt_public.pem
	@echo "✓ Keys generated in secrets/ directory"

setup:
	@echo "Setting up development environment..."
	@make gen-keys
	@cp .env.example .env
	@echo "✓ Setup complete. Please update .env with your configuration"

dev:
	@make docker-up
	@sleep 5
	@make migrate-up
	@make run
