package clickhouse

import (
	"github.com/muxinc/cockroach-sqlc/internal/sql/catalog"
)

func defaultSchema(name string) *catalog.Schema {
	return &catalog.Schema{Name: name}
}
