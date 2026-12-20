# Database migrations

The application applies schema version `0001_edumatch_smart_builder` at startup through GORM `AutoMigrate` in `internal/config/database.go`. It creates or adds the project tables, fields, indexes, unique constraints, and foreign keys without dropping existing tables or rows, then records the applied version in the PostgreSQL `migrations` table.

The Go entity definitions are the authoritative schema; this project does not maintain a second, manually applied SQL schema. For a local database, run the backend with a valid `DATABASE_URL`. Before a production upgrade, back up PostgreSQL and review entity changes before deploying the new backend.
