package postgresql

import (
	"github.com/muxinc/cockroach-sqlc/internal/sql/catalog"
)

func pgTemp() *catalog.Schema {
	return &catalog.Schema{Name: "pg_temp"}
}
