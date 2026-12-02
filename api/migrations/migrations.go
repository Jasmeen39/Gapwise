package migrations

import "embed"

// FS embeds all migration SQL files into the compiled Go binary.
// This allows migration runners to access migrations without needing files on disk.
//
//go:embed *.sql
var FS embed.FS

