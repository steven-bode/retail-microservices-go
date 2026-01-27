#!/bin/bash
# Startet die komplette SoftServe Development Environment

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}Starting SoftServe Development Environment...${NC}"

# 1. Starte Infrastructure
echo -e "\n${BLUE}[1/4] Starting infrastructure (Docker Compose)...${NC}"
cd "$PROJECT_ROOT"
./scripts/dev-up.sh

# 2. Warte kurz, bis alles bereit ist
echo -e "\n${BLUE}[2/4] Waiting for services to be ready...${NC}"
sleep 3

# 3. Starte catalog-service im Hintergrund
echo -e "\n${BLUE}[3/4] Starting catalog-service...${NC}"
cd "$PROJECT_ROOT"
nohup go run ./cmd/catalog-service/main.go > logs/catalog-service.log 2>&1 &
CATALOG_PID=$!
echo $CATALOG_PID > logs/catalog-service.pid
echo -e "${GREEN}✓ catalog-service started (PID: $CATALOG_PID)${NC}"

# 4. Starte pricing-service im Hintergrund
echo -e "\n${BLUE}[4/4] Starting pricing-service...${NC}"
nohup go run ./cmd/pricing-service/main.go > logs/pricing-service.log 2>&1 &
PRICING_PID=$!
echo $PRICING_PID > logs/pricing-service.pid
echo -e "${GREEN}✓ pricing-service started (PID: $PRICING_PID)${NC}"

# Warte kurz und prüfe ob Services laufen
sleep 2

if ! kill -0 $CATALOG_PID 2>/dev/null; then
    echo -e "${RED}✗ catalog-service failed to start. Check logs/catalog-service.log${NC}"
    exit 1
fi

if ! kill -0 $PRICING_PID 2>/dev/null; then
    echo -e "${RED}✗ pricing-service failed to start. Check logs/pricing-service.log${NC}"
    exit 1
fi

echo -e "\n${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${GREEN}✓ All services are running!${NC}"
echo -e "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"

echo -e "\n${YELLOW}Services:${NC}"
echo -e "  • catalog-service:  ${BLUE}http://localhost:8080${NC} (PID: $CATALOG_PID)"
echo -e "  • pricing-service:  ${BLUE}http://localhost:8081${NC} (PID: $PRICING_PID)"
echo -e "  • Prometheus:       ${BLUE}http://localhost:9090${NC}"
echo -e "  • Grafana:          ${BLUE}http://localhost:3000${NC} (admin/admin)"
echo -e "  • Jaeger:           ${BLUE}http://localhost:16686${NC}"

echo -e "\n${YELLOW}Logs:${NC}"
echo -e "  • catalog-service:  ${BLUE}tail -f logs/catalog-service.log${NC}"
echo -e "  • pricing-service:  ${BLUE}tail -f logs/pricing-service.log${NC}"

echo -e "\n${YELLOW}Quick Test:${NC}"
echo -e "  ${BLUE}curl http://localhost:8080/healthz${NC}"
echo -e "  ${BLUE}curl http://localhost:8081/healthz${NC}"

echo -e "\n${YELLOW}Stop all services:${NC}"
echo -e "  ${BLUE}./scripts/dev-stop.sh${NC}"

echo -e "\n${GREEN}Happy coding! 🚀${NC}\n"
