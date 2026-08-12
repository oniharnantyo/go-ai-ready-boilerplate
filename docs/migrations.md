# Database Migrations Guide

This project uses [golang-migrate/migrate](https://github.com/golang-migrate/migrate) for database migrations with PostgreSQL.

## Current Setup

✅ **Infrastructure**: Migration system is fully implemented
✅ **Existing Migrations**: 
- `0001_create_tasks.sql` - Creates tasks table
- `0002_create_audit_logs.sql` - Creates audit_logs table
✅ **Database**: PostgreSQL 16 via Docker Compose

## Quick Start

### 1. Start PostgreSQL Database
```bash
make db-up
```

This starts PostgreSQL using Docker Compose with default credentials:
- **User**: `app`
- **Password**: `app`  
- **Database**: `app`
- **Port**: `5432`

### 2. Set Database URL
```bash
export DATABASE_URL="postgres://app:app@localhost:5432/app?sslmode=disable"
```

Or add to `config.yaml`:
```yaml
database_url: "postgres://app:app@localhost:5432/app?sslmode=disable"
```

### 3. Run Migrations
```bash
make migrate
```

Or directly:
```bash
go run . migrate --dir migrations
```

## Creating New Migrations

### Using the Helper Script (Recommended)

```bash
make migration-create NAME=add_categories_table
```

This creates two files:
- `migrations/0003_add_categories_table.up.sql` - Apply migration
- `migrations/0003_add_categories_table.down.sql` - Rollback migration

### Example Migration

**File: `migrations/0003_add_categories_table.up.sql`**
```sql
-- 0003: add categories table
CREATE TABLE IF NOT EXISTS categories (
    id         TEXT PRIMARY KEY,
    name       TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_categories_name ON categories (name);
```

**File: `migrations/0003_add_categories_table.down.sql`**
```sql
-- 0003: add categories table (rollback)
DROP INDEX IF EXISTS idx_categories_name;
DROP TABLE IF EXISTS categories;
```

### Migration Best Practices

1. **One change per migration**: Each migration should make one logical schema change
2. **Always provide rollback**: The `.down.sql` file must reverse the `.up.sql` changes
3. **Use IF EXISTS/IF NOT EXISTS**: Makes migrations idempotent and safer
4. **Add indexes separately**: Create indexes after tables, in separate migrations if large
5. **Test rollbacks**: Always verify your `.down.sql` works correctly

## Migration Commands

### Apply All Pending Migrations
```bash
go run . migrate --dir migrations
```

### Apply with Specific Database URL
```bash
go run . migrate --dir migrations --database-url "postgres://user:pass@host:5432/db?sslmode=disable"
```

### Using Makefile Target
```bash
make migrate
```

## Advanced Usage

### Check Migration Version
The migrator tracks which migrations have been applied. Check the database:
```sql
SELECT * FROM schema_migrations;
```

### Rollback Last Migration
Currently, only `Up()` is exposed via CLI. For rollbacks, you'd need to extend the migrator adapter to expose `Down()`.

### Production Considerations

1. **Always test migrations** on a copy of production data first
2. **Back up production database** before running migrations
3. **Use transactions** for atomic changes (handled by golang-migrate)
4. **Monitor migration performance** on large tables
5. **Plan for zero-downtime** deployments for production services

## Troubleshooting

### Database Connection Issues
```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# Check database logs
docker compose logs db
```

### Migration Already Applied
golang-migrate tracks applied migrations and will skip them automatically. This is normal behavior.

### "Dirty" Migration State
If a migration failed midway, the schema might be in a "dirty" state. Check the `schema_migrations` table and manually fix or drop/recreate the database.

## Docker Compose Workflow

### Full Stack (Database + API)
```bash
make up
```

This starts both PostgreSQL and the API server with proper dependencies.

### Database Only
```bash
make db-up
```

### Stop Database
```bash
make db-down
```

## Architecture Notes

The migration system follows the hexagonal architecture pattern:
- **Location**: `internal/adapters/migrate/`
- **Type**: Driven adapter (infrastructure concern)
- **Integration**: Uses industry-standard `golang-migrate` library
- **Drivers**: 
  - Source: `file://` (file-based migrations)
  - Database: `pgx/v5` (PostgreSQL driver)

The migrator is CLI-native - no external migration tools required beyond the Go binary itself.

## Further Reference

- [golang-migrate Documentation](https://github.com/golang-migrate/migrate)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Project Architecture](./architecture.md)
