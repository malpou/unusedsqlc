package noissues

import (
	"context"
	"database/sql"
)

func main() {
	db, _ := sql.Open("postgres", "")
	queries := New(db)
	ctx := context.Background()

	// Use all queries
	queries.GetAllUsers(ctx)
	queries.CountUsers(ctx)

	// All queries are used, so no issues should be reported
}
