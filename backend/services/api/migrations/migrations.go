// Package migrations embeds the versioned SQL migrations (golang-migrate
// format: NNNNNN_name.up.sql / NNNNNN_name.down.sql) so the API can apply them
// at startup without external tooling.
package migrations

import "embed"

//go:embed *.up.sql *.down.sql
var FS embed.FS
