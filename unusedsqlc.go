// Package unusedsqlc provides a linter for detecting unused sqlc queries in Go projects.
package unusedsqlc

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"sort"
)

// Message represents a linter message with position information.
type Message struct {
	Pos     token.Position
	Message string
}

// UnusedSQLc is the main linter implementation.
type UnusedSQLc struct {
	config *Config
}

// New creates a new UnusedSQLc linter with the given configuration.
func New(config *Config) *UnusedSQLc {
	if config == nil {
		config = DefaultConfig()
	}
	return &UnusedSQLc{
		config: config,
	}
}

// Run executes the linter on the provided AST files and returns any unused query messages.
func (u *UnusedSQLc) Run(files []*ast.File, fset *token.FileSet, dir string) ([]Message, error) {
	if dir == "" && len(files) > 0 {
		pos := fset.Position(files[0].Pos())
		dir = filepath.Dir(pos.Filename)
	}

	parser := NewQueryParser(u.config)
	queries, err := parser.ParseDirectory(dir)
	if err != nil {
		return nil, fmt.Errorf("parsing SQL files: %w", err)
	}

	if len(queries) == 0 {
		return nil, nil
	}

	analyzer := NewUsageAnalyzer(u.config)
	usedQueries := analyzer.FindUsedQueries(files, fset, queries)

	var messages []Message
	for _, query := range queries {
		if !usedQueries[query.Name] && !u.config.IsQueryExcluded(query.Name) {
			if u.config.GolangciLintMode {
				// In golangci-lint mode, try to find the corresponding Go method
				goPos := findQueryMethodInGoFiles(files, query.Name)
				if goPos != token.NoPos {
					// Found the Go method, report at that position
					msg := Message{
						Pos: fset.Position(goPos),
						Message: fmt.Sprintf("unused sqlc query %q defined at %s:%d",
							query.Name, filepath.Base(query.Filename), query.Line),
					}
					messages = append(messages, msg)
				} else if len(files) > 0 && files[0].Package != token.NoPos {
					// Couldn't find the Go method, report at package declaration
					// This ensures golangci-lint can display the issue
					msg := Message{
						Pos: fset.Position(files[0].Package),
						Message: fmt.Sprintf("unused sqlc query %q defined at %s:%d (could not locate Go method)",
							query.Name, filepath.Base(query.Filename), query.Line),
					}
					messages = append(messages, msg)
				}
			} else {
				// Original behavior for standalone usage
				msg := Message{
					Pos: token.Position{
						Filename: query.Filename,
						Line:     query.Line,
						Column:   1,
					},
					Message: fmt.Sprintf("unused sqlc query %q defined at %s:%d",
						query.Name, filepath.Base(query.Filename), query.Line),
				}
				messages = append(messages, msg)
			}
		}
	}

	sort.Slice(messages, func(i, j int) bool {
		if messages[i].Pos.Filename != messages[j].Pos.Filename {
			return messages[i].Pos.Filename < messages[j].Pos.Filename
		}
		return messages[i].Pos.Line < messages[j].Pos.Line
	})

	return messages, nil
}

// Run is a convenience function that creates a linter with default configuration and runs it.
func Run(files []*ast.File, fset *token.FileSet, dir string) ([]Message, error) {
	linter := New(nil)
	return linter.Run(files, fset, dir)
}

// findQueryMethodInGoFiles searches for a method with the given query name in the Go AST.
// It returns the position of the method declaration if found, or token.NoPos if not found.
func findQueryMethodInGoFiles(files []*ast.File, queryName string) token.Pos {
	for _, file := range files {
		// Look for method declarations matching the query name
		var foundPos token.Pos
		ast.Inspect(file, func(n ast.Node) bool {
			if node, ok := n.(*ast.FuncDecl); ok {
				if node.Name != nil && node.Name.Name == queryName {
					foundPos = node.Name.Pos()
					return false // Stop searching once found
				}
			}
			return true
		})
		if foundPos != token.NoPos {
			return foundPos
		}
	}
	return token.NoPos
}
