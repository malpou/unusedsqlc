package unusedsqlc_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/malpou/unusedsqlc"
)

func TestGolangciLintIntegration(t *testing.T) {
	dir := "fixtures/test_golangci_mode"
	fset := token.NewFileSet()

	// Parse Go files in the directory
	pkgs, err := parser.ParseDir(fset, dir, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("failed to parse directory: %v", err)
	}

	var files []*ast.File
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			files = append(files, file)
		}
	}

	// Test with GolangciLintMode enabled
	t.Run("golangci-lint mode", func(t *testing.T) {
		config := unusedsqlc.DefaultConfig()
		config.GolangciLintMode = true
		linter := unusedsqlc.New(config)

		absDir, _ := filepath.Abs(dir)
		messages, runErr := linter.Run(files, fset, absDir)
		if runErr != nil {
			t.Fatalf("unexpected error: %v", runErr)
		}

		// Should find UnusedQuery
		if len(messages) != 1 {
			t.Fatalf("expected 1 message, got %d", len(messages))
		}

		msg := messages[0]

		// Check the message content
		if !strings.Contains(msg.Message, "UnusedQuery") {
			t.Errorf("expected message to contain 'UnusedQuery', got: %s", msg.Message)
		}

		// Check that it references the SQL file location
		if !strings.Contains(msg.Message, "queries.sql") {
			t.Errorf("expected message to reference queries.sql, got: %s", msg.Message)
		}

		// In golangci-lint mode, position should be in a Go file
		if strings.HasSuffix(msg.Pos.Filename, ".sql") {
			t.Errorf("expected position to be in Go file, got: %s", msg.Pos.Filename)
		}

		// Should point to the UnusedQuery method or package declaration
		if msg.Pos.Line == 0 {
			t.Errorf("expected valid line number, got 0")
		}

		t.Logf("Message position: %s:%d", msg.Pos.Filename, msg.Pos.Line)
		t.Logf("Message content: %s", msg.Message)
	})

	// Test with standard mode
	t.Run("standard mode", func(t *testing.T) {
		config := unusedsqlc.DefaultConfig()
		config.GolangciLintMode = false
		linter := unusedsqlc.New(config)

		absDir, _ := filepath.Abs(dir)
		messages, runErr := linter.Run(files, fset, absDir)
		if runErr != nil {
			t.Fatalf("unexpected error: %v", runErr)
		}

		// Should find UnusedQuery
		if len(messages) != 1 {
			t.Fatalf("expected 1 message, got %d", len(messages))
		}

		msg := messages[0]

		// In standard mode, position should be in SQL file
		if !strings.HasSuffix(msg.Pos.Filename, ".sql") {
			t.Errorf("expected position to be in SQL file, got: %s", msg.Pos.Filename)
		}

		t.Logf("Message position: %s:%d", msg.Pos.Filename, msg.Pos.Line)
		t.Logf("Message content: %s", msg.Message)
	})
}
