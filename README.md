# Task Manager API

A production-ready REST HTTP API in Go for task management, built for the Senior Golang API Test. It supports task creation, assignment, completion, validation, listing, and an assignment plan, using PostgreSQL, JWT authentication, and structured logging.

## Features

- **Endpoints**:
  - `POST /api/login`: Returns JWT for admin/worker.
  - `POST /api/tasks`: Creates tasks (admin-only).
  - `GET /api/tasks/request`: Assigns pending tasks (admin/worker).
  - `POST /api/tasks/:id/complete`: Completes tasks (admin/assigned worker).
  - `POST /api/tasks/:id/validate`: Validates/rejects tasks (admin-only).
  - `GET /api/tasks`: Lists tasks with filters.
  - `GET /api/assignment-plan`: Previews task assignments (admin-only).

- **Production-Ready**:
  - JWT authentication with role-based access.
  - Structured logging with `zerolog`.
  - Error handling with consistent HTTP codes.
  - Graceful shutdown on SIGINT/SIGTERM.
  - PostgreSQL with migrations.
  - E2E tests for all endpoints.
  - Dockerized deployment.

## Prerequisites

- Go 1.23+
- Docker and Docker Compose

## Setup and Running

1. **Clone Repository**:
   ```bash
   git clone <repository-url>
   cd task-manager-api-test
   ```

2. **Start Services**:
   ```bash
   make docker-setup ENV=development
   ```

3. **Test API**:
   ```bash
   curl -X POST http://localhost:8080/api/login -H "Content-Type: application/json" -d '{"username":"admin","password":"password"}'
   ```

4. **Run Tests**:
   ```bash
   go test -v ./...
   ```

5. **Stop Services**:
   ```bash
   make stop-db
   ```

## Makefile Functionalities

- `deps`: Installs dependencies (`godotenv`, `go mod tidy`).
- `generate-hashes`: Generates bcrypt hashes for user passwords.
- `migrate`: Applies database migrations.
- `reset-db`: Drops and recreates database schema with seeded users.
- `start-db`: Starts PostgreSQL and API via docker-compose.
- `stop-db`: Stops all services.
- `build`: Builds the Go binary.
- `run`: Runs the application locally.
- `docker-build`: Builds the Docker image.
- `docker-run`: Runs the application in Docker (standalone).
- `docker-setup`: Full setup (dependencies, database, services).
- `clean`: Removes generated files.

## Design Decisions

- **Gin**: Fast, simple framework for REST APIs.
- **PostgreSQL**: Reliable persistence with `pgx/v5`.
- **JWT**: Secure authentication with role-based access.
- **Zerolog**: Structured, high-performance logging.
- **Docker**: Multi-stage Dockerfile for efficient builds.
- **E2E Tests**: Validates workflows using `testify/assert`.
- **Retries**: Database connection retries for Docker reliability.

## Trade-offs

- Prioritized E2E tests, core endpoints over unit tests due to 4-hour limit.
- Simple greedy algorithm for assignment plan; advanced algorithms deferred.
- Basic input validation; robust sanitization omitted.

## Missing Features

- Unit tests for handlers and database methods.
- Rate limiting to prevent abuse.
- Prometheus metrics for monitoring.
- Database indexes for performance.
- Configurable retry parameters.

## Issues Encountered

- Fixed `DB_HOST` mismatch (`localhost` to `taskmanager-db`).
- Resolved `sed` escaping issues in `generate_hashes.sh`.
- Handled Docker container name conflicts.

## LLM Usage

- **Tool**: Grok 3 by xAI.
- **Usage**: Generated boilerplate code, debugged connection issues, drafted README, and commit messages. All code reviewed and adjusted for correctness.
- **Impact**: Accelerated development while ensuring Go best practices.

## Future Improvements

- Add unit tests.
- Implement rate limiting and metrics.
- Enhance validation and indexing.