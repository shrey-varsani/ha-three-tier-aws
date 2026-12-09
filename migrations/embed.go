package migrations

import "embed"

// Files exposes the embedded SQL migration scripts for startup execution.
//
//go:embed *.sql
var Files embed.FS
