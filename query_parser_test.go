package unusedsqlc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestQueryParserEdgeCases(t *testing.T) {
	t.Run("parse query with different sqlc types", func(t *testing.T) {
		// Create temp file with various query types
		tmpDir := t.TempDir()
		sqlFile := filepath.Join(tmpDir, "queries.sql")

		content := `-- name: GetOne :one
SELECT * FROM users;

-- name: GetMany :many
SELECT * FROM posts;

-- name: ExecQuery :exec
DELETE FROM users WHERE id = $1;

-- name: ExecRows :execrows
UPDATE users SET active = false;

-- name: ExecResult :execresult
INSERT INTO users (name) VALUES ($1);

-- name: CopyFromQuery :copyfrom
INSERT INTO logs (message, timestamp);
`

		if err := os.WriteFile(sqlFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		parser := NewQueryParser(nil)
		queries, err := parser.ParseFile(sqlFile)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		expectedQueries := map[string]string{
			"GetOne":        "one",
			"GetMany":       "many",
			"ExecQuery":     "exec",
			"ExecRows":      "execrows",
			"ExecResult":    "execresult",
			"CopyFromQuery": "copyfrom",
		}

		if len(queries) != len(expectedQueries) {
			t.Errorf("expected %d queries, got %d", len(expectedQueries), len(queries))
		}

		for _, q := range queries {
			expectedType, ok := expectedQueries[q.Name]
			if !ok {
				t.Errorf("unexpected query: %s", q.Name)
				continue
			}
			if q.Type != expectedType {
				t.Errorf("query %s: expected type %s, got %s", q.Name, expectedType, q.Type)
			}
		}
	})

	t.Run("handle malformed queries", func(t *testing.T) {
		tmpDir := t.TempDir()
		sqlFile := filepath.Join(tmpDir, "bad.sql")

		content := `-- This is a regular comment
-- name: missing type
-- name : ExtraSpace :one
--name:NoSpace:one
-- name: ValidQuery :one
SELECT * FROM users;
`

		if err := os.WriteFile(sqlFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		parser := NewQueryParser(nil)
		queries, err := parser.ParseFile(sqlFile)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Should only find ValidQuery
		if len(queries) != 1 {
			t.Errorf("expected 1 valid query, got %d", len(queries))
		}

		if len(queries) > 0 && queries[0].Name != "ValidQuery" {
			t.Errorf("expected ValidQuery, got %s", queries[0].Name)
		}
	})

	t.Run("handle non-existent file", func(t *testing.T) {
		parser := NewQueryParser(nil)
		_, err := parser.ParseFile("/non/existent/file.sql")
		if err == nil {
			t.Error("expected error for non-existent file")
		}
	})
}

func TestPatternMatching(t *testing.T) {
	tests := []struct {
		pattern string
		str     string
		match   bool
	}{
		// Exact match
		{"GetUser", "GetUser", true},
		{"GetUser", "GetUsers", false},

		// Prefix wildcard
		{"Get*", "GetUser", true},
		{"Get*", "GetAnything", true},
		{"Get*", "SetUser", false},

		// Suffix wildcard
		{"*User", "GetUser", true},
		{"*User", "DeleteUser", true},
		{"*User", "GetUsers", false},

		// Contains wildcard
		{"*User*", "GetUserById", true},
		{"*User*", "UserSettings", true},
		{"*User*", "GetPost", false},

		// Middle wildcard
		{"Get*ById", "GetUserById", true},
		{"Get*ById", "GetPostById", true},
		{"Get*ById", "GetUser", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.str, func(t *testing.T) {
			result := matchPattern(tt.pattern, tt.str)
			if result != tt.match {
				t.Errorf("matchPattern(%q, %q) = %v, want %v",
					tt.pattern, tt.str, result, tt.match)
			}
		})
	}
}
