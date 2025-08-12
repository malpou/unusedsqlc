package basic // want "SQLc query 'UnusedQuery' defined in queries.sql:16 is never used"

import (
	"context"
	"database/sql"
)

func main() {
	db, _ := sql.Open("postgres", "")
	queries := New(db)
	ctx := context.Background()

	// Use some queries (but not UnusedQuery)
	queries.GetUser(ctx, 1)
	queries.ListUsers(ctx)
	queries.CreateUser(ctx, "test")
	queries.UpdateUser(ctx, UpdateUserParams{ID: 1, Name: "updated"})
	queries.DeleteUser(ctx, 1)

	// UnusedQuery is never called
}
