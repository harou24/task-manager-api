# Build stage
FROM golang:1.23 AS builder

WORKDIR /app

# Copy go.mod and go.sum for dependency caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o task-manager-api ./cmd/main.go

# Run stage
FROM alpine:3.22

WORKDIR /app

# Install ca-certificates for HTTPS requests (if needed)
RUN apk --no-cache add ca-certificates

# Copy the binary from the builder stage
COPY --from=builder /app/task-manager-api .

# Copy environment file (default to .env.dev, overridden in production)
COPY .env.dev ./

# Expose port
EXPOSE 8080

# Command to run the application
CMD ["./task-manager-api"]
