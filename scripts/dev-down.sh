#!/bin/bash
set -e

echo "Stopping SoftServe Development Environment..."

# Navigate to project root
cd "$(dirname "$0")/.."

# Stop Docker Compose services
docker-compose -f deploy/compose/docker-compose.yml down

echo "Development environment stopped."
