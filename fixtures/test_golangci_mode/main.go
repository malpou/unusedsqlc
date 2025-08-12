package test_golangci_mode

import (
	"context"
	"database/sql"
)

// Simulated sqlc-generated methods (normally in queries.sql.go)
type Queries struct {
	db *sql.DB
}

func New(db *sql.DB) *Queries {
	return &Queries{db: db}
}

// GetUser - This method corresponds to the GetUser query
func (q *Queries) GetUser(ctx context.Context, id int) error {
	// Simulated implementation
	return nil
}

// UnusedQuery - This method corresponds to the UnusedQuery query
// This method is defined but never called, so it should be reported as unused
func (q *Queries) UnusedQuery(ctx context.Context) error {
	// Simulated implementation
	return nil
}

func main() {
	db, _ := sql.Open("postgres", "")
	queries := New(db)
	ctx := context.Background()

	// Only use GetUser, not UnusedQuery
	queries.GetUser(ctx, 1)
}
