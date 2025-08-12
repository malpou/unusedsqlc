package unusedsqlc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestUsageAnalyzer(t *testing.T) {
	t.Run("detect direct method calls", func(t *testing.T) {
		code := `
package main

func main() {
	queries.GetUser(ctx, 1)
	queries.ListUsers(ctx)
	result := queries.DeleteUser(ctx, 2)
	_ = result
}
`
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "test.go", code, 0)
		if err != nil {
			t.Fatal(err)
		}

		queries := []*SQLQuery{
			{Name: "GetUser"},
			{Name: "ListUsers"},
			{Name: "DeleteUser"},
			{Name: "UnusedQuery"},
		}

		analyzer := NewUsageAnalyzer(nil)
		used := analyzer.FindUsedQueries([]*ast.File{file}, fset, queries)

		expectedUsed := []string{"GetUser", "ListUsers", "DeleteUser"}
		for _, name := range expectedUsed {
			if !used[name] {
				t.Errorf("expected %s to be marked as used", name)
			}
		}

		if used["UnusedQuery"] {
			t.Error("UnusedQuery should not be marked as used")
		}
	})

	t.Run("detect method references", func(t *testing.T) {
		code := `
package main

func main() {
	fn := queries.GetUser
	executeQuery(queries.ListUsers)
	
	handlers := map[string]func(){
		"delete": queries.DeleteUser,
	}
	_ = fn
	_ = handlers
}
`
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "test.go", code, 0)
		if err != nil {
			t.Fatal(err)
		}

		queries := []*SQLQuery{
			{Name: "GetUser"},
			{Name: "ListUsers"},
			{Name: "DeleteUser"},
		}

		analyzer := NewUsageAnalyzer(nil)
		used := analyzer.FindUsedQueries([]*ast.File{file}, fset, queries)

		// All queries should be detected as used when passed as function references
		for _, q := range queries {
			if !used[q.Name] {
				t.Errorf("expected %s to be marked as used", q.Name)
			}
		}
	})

	t.Run("ignore generated files", func(t *testing.T) {
		code := `
package main

func main() {
	queries.GetUser(ctx, 1)
}
`
		fset := token.NewFileSet()
		// Simulate a generated file
		file, err := parser.ParseFile(fset, "queries.sql.go", code, 0)
		if err != nil {
			t.Fatal(err)
		}

		queries := []*SQLQuery{
			{Name: "GetUser"},
		}

		config := &Config{IgnoreGenerated: true}
		analyzer := NewUsageAnalyzer(config)
		used := analyzer.FindUsedQueries([]*ast.File{file}, fset, queries)

		// Should not find any usage in generated files
		if used["GetUser"] {
			t.Error("should ignore usage in generated files")
		}
	})
}
