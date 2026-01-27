#!/bin/bash
# Zeigt Logs aller Services

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}Showing logs (Ctrl+C to exit)...${NC}\n"

# Zeige beide Logs gleichzeitig mit tail -f
tail -f "$PROJECT_ROOT/logs/catalog-service.log" \
        "$PROJECT_ROOT/logs/pricing-service.log" \
        2>/dev/null | awk '
/catalog-service/ {print "\033[0;32m[CATALOG]\033[0m " $0; next}
/pricing-service/ {print "\033[0;34m[PRICING]\033[0m " $0; next}
{print $0}
'
