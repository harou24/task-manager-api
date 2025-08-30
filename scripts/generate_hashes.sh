#!/bin/bash
# Generate bcrypt hashes and update migrations/init.sql

# Load environment file
ENV=${ENV:-development}
ENV_FILE=".env.dev"
if [ "$ENV" = "production" ]; then
    ENV_FILE=".env.prod"
fi

if [ ! -f "$ENV_FILE" ]; then
    echo "Error: $ENV_FILE not found"
    exit 1
fi

# Source and export environment variables
set -a # Automatically export all variables
source "$ENV_FILE"
set +a # Disable automatic export

# Verify required environment variables
if [ -z "$ADMIN_PASSWORD" ] || [ -z "$WORKER_PASSWORD" ]; then
    echo "Error: ADMIN_PASSWORD and WORKER_PASSWORD must be set in $ENV_FILE"
    exit 1
fi

# Check if migrations/init.sql exists
if [ ! -f "migrations/init.sql" ]; then
    echo "Error: migrations/init.sql not found"
    exit 1
fi

# Generate bcrypt hashes
echo "Generating bcrypt hashes..."
go run scripts/generate_hashes.go > scripts/hashes.txt 2>&1
if [ $? -ne 0 ]; then
    echo "Error: Failed to generate hashes"
    cat scripts/hashes.txt
    exit 1
fi

# Extract hashes and escape special characters
ADMIN_HASH=$(grep "Admin hash:" scripts/hashes.txt | cut -d' ' -f3 | sed 's/[\$\&\/]/\\&/g')
WORKER_HASH=$(grep "Worker hash:" scripts/hashes.txt | cut -d' ' -f3 | sed 's/[\$\&\/]/\\&/g')

if [ -z "$ADMIN_HASH" ] || [ -z "$WORKER_HASH" ]; then
    echo "Error: Failed to extract hashes from scripts/hashes.txt"
    cat scripts/hashes.txt
    exit 1
fi

# Update init.sql with hashes
sed "s|ADMIN_PASSWORD_HASH|$ADMIN_HASH|" migrations/init.sql > migrations/temp.sql
if [ $? -ne 0 ]; then
    echo "Error: Failed to replace ADMIN_PASSWORD_HASH"
    exit 1
fi

sed "s|WORKER_PASSWORD_HASH|$WORKER_HASH|" migrations/temp.sql > migrations/init_with_hashes.sql
if [ $? -ne 0 ]; then
    echo "Error: Failed to replace WORKER_PASSWORD_HASH"
    rm migrations/temp.sql
    exit 1
fi

rm migrations/temp.sql
echo "Generated migrations/init_with_hashes.sql with updated password hashes"
