#!/bin/bash
# create-migration.sh - Create a new migration file with proper naming convention

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

MIGRATIONS_DIR="${1:-migrations}"

if [ -z "$2" ]; then
    echo "Usage: $0 [migrations_dir] <migration_name>"
    echo "Example: $0 add_user_indexes"
    echo "Example: $0 migrations create_categories_table"
    exit 1
fi

MIGRATION_NAME="$2"

# Find the next version number
LATEST_VERSION=$(ls -1 "$MIGRATIONS_DIR"/*.sql 2>/dev/null | grep -oE '[0-9]{4}' | sort -n | tail -1) || echo "0"
NEXT_VERSION=$((LATEST_VERSION + 1))
VERSION=$(printf "%04d" "$NEXT_VERSION")

TIMESTAMP=$(date +%Y%m%d%H%M%S)
UP_FILE="${MIGRATIONS_DIR}/${VERSION}_${MIGRATION_NAME}.up.sql"
DOWN_FILE="${MIGRATIONS_DIR}/${VERSION}_${MIGRATION_NAME}.down.sql"

# Create migration files
cat > "$UP_FILE" <<EOF
-- ${VERSION}: ${MIGRATION_NAME}
-- Migration created: ${TIMESTAMP}

-- Your UP migration SQL goes here
EOF

cat > "$DOWN_FILE" <<EOF
-- ${VERSION}: ${MIGRATION_NAME} (rollback)
-- Migration created: ${TIMESTAMP}

-- Your DOWN migration SQL goes here
EOF

echo -e "${GREEN}✓${NC} Created migration files:"
echo "  ${BLUE}${UP_FILE}${NC}"
echo "  ${BLUE}${DOWN_FILE}${NC}"
echo ""
echo "Next steps:"
echo "1. Edit the UP file with your migration SQL"
echo "2. Edit the DOWN file with your rollback SQL"
echo "3. Run: go run . migrate --dir ${MIGRATIONS_DIR}"
