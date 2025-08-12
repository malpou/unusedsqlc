package crosspackage // want "SQLc query 'DeleteProduct' defined in queries.sql:7 is never used"

import (
	"context"
	"database/sql"
)

func main() {
	db, _ := sql.Open("postgres", "")
	queries := New(db)
	ctx := context.Background()

	// Use some queries but not DeleteProduct
	queries.GetProduct(ctx, 1)
	queries.ListProducts(ctx)

	// DeleteProduct is never called
}
