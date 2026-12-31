// Package migrations supplies the same ordered SQL to the server and migration command.
package migrations

import "embed"

// Up contains only forward migrations. Startup and cmd/migrate never read *.down.sql
// and never delete schema_migrations rows. Rollback is a manual operator decision:
// run one down script, then remove that version from schema_migrations. A down script
// must not delete rows that no longer match the values it originally seeded.
//
//go:embed *.up.sql
var Up embed.FS
