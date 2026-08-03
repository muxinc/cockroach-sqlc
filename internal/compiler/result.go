package compiler

import (
	"github.com/muxinc/cockroach-sqlc/internal/sql/catalog"
)

type Result struct {
	Catalog *catalog.Catalog
	Queries []*Query
}
