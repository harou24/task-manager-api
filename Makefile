# Default environment
ENV ?= development

# Environment file based on ENV
ENV_FILE = .env.dev
ifeq ($(ENV),production)
    ENV_FILE = .env.prod
endif

# Install dependencies
deps:
	go get github.com/joho/godotenv
	go mod tidy

# Generate bcrypt hashes and update migration
generate-hashes:
	@if [ ! -f "$(ENV_FILE)" ]; then echo "Error: $(ENV_FILE) not found"; exit 1; fi
	@ENV=$(ENV) bash ./scripts/generate_hashes.sh
	@if [ ! -f migrations/init_with_hashes.sql ]; then echo "Error: Failed to generate migrations/init_with_hashes.sql"; exit 1; fi

# Apply database migration (assumes PostgreSQL is running)
migrate:
	docker exec -i taskmanager-db psql -U test -d taskmanager < migrations/init_with_hashes.sql

# Reset and apply database migration
reset-db: generate-hashes
	docker exec -i taskmanager-db psql -U test -d taskmanager -c "DROP TABLE IF EXISTS tasks, users CASCADE;"
	$(MAKE) migrate

# Start PostgreSQL and application via docker-compose
start-db:
	docker-compose up -d
	@echo "Waiting for PostgreSQL to start..."
	@sleep 5

# Stop PostgreSQL and application
stop-db:
	docker-compose down

# Build the Go application
build:
	go build -o task-manager-api ./cmd/main.go

# Run the application locally
run: build
	./task-manager-api

# Build the Docker image
docker-build:
	docker build -t task-manager-api .

# Run the application in Docker (standalone, for testing)
docker-run: docker-build
	docker run --rm -p 8080:8080 --env-file $(ENV_FILE) --name task-manager-api task-manager-api

# Full setup: reset database and start services with docker-compose
docker-setup: deps start-db reset-db

# Clean up
clean:
	rm -f task-manager-api migrations/init_with_hashes.sql migrations/temp.sql scripts/hashes.txt

.PHONY: deps generate-hashes migrate reset-db start-db stop-db build run docker-build docker-run setup docker-setup clean
