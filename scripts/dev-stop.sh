#!/bin/bash
# Stoppt die komplette SoftServe Development Environment

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}Stopping SoftServe Development Environment...${NC}"

# 1. Stoppe catalog-service
if [ -f "$PROJECT_ROOT/logs/catalog-service.pid" ]; then
    CATALOG_PID=$(cat "$PROJECT_ROOT/logs/catalog-service.pid")
    if kill -0 $CATALOG_PID 2>/dev/null; then
        echo -e "${YELLOW}Stopping catalog-service (PID: $CATALOG_PID)...${NC}"
        kill $CATALOG_PID
        echo -e "${GREEN}✓ catalog-service stopped${NC}"
    else
        echo -e "${YELLOW}catalog-service is not running${NC}"
    fi
    rm -f "$PROJECT_ROOT/logs/catalog-service.pid"
fi

# 2. Stoppe pricing-service
if [ -f "$PROJECT_ROOT/logs/pricing-service.pid" ]; then
    PRICING_PID=$(cat "$PROJECT_ROOT/logs/pricing-service.pid")
    if kill -0 $PRICING_PID 2>/dev/null; then
        echo -e "${YELLOW}Stopping pricing-service (PID: $PRICING_PID)...${NC}"
        kill $PRICING_PID
        echo -e "${GREEN}✓ pricing-service stopped${NC}"
    else
        echo -e "${YELLOW}pricing-service is not running${NC}"
    fi
    rm -f "$PROJECT_ROOT/logs/pricing-service.pid"
fi

# 3. Stoppe Docker Compose
echo -e "\n${YELLOW}Stopping infrastructure (Docker Compose)...${NC}"
cd "$PROJECT_ROOT"
./scripts/dev-down.sh

echo -e "\n${GREEN}✓ All services stopped!${NC}\n"
