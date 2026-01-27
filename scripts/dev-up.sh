#!/bin/bash
set -e

echo "Starting SoftServe Development Environment..."

# Navigate to project root
cd "$(dirname "$0")/.."

# Start Docker Compose services
echo "Starting infrastructure services..."
docker-compose -f deploy/compose/docker-compose.yml up -d

# Wait for databases to be ready
echo "Waiting for databases to be ready..."
sleep 10

# Run migrations
echo "Running migrations..."
make migrate

echo ""
echo "Development environment is ready!"
echo ""
echo "Services:"
echo "  - PostgreSQL (catalog): localhost:5432"
echo "  - PostgreSQL (pricing): localhost:5433"
echo "  - NATS: localhost:4222"
echo "  - Prometheus: http://localhost:9090"
echo "  - Grafana: http://localhost:3000 (admin/admin)"
echo "  - Jaeger: http://localhost:16686"
echo ""
echo "Next steps:"
echo "  1. Run 'make run-catalog' in one terminal"
echo "  2. Run 'make run-pricing' in another terminal"
echo "  3. Test API: curl http://localhost:8080/healthz"
echo ""
