package migrations

import "embed"

// FS embeds all SQL migration files under migrations/.
//
//go:embed *.sql
var FS embed.FS
