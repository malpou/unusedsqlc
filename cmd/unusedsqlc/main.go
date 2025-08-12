package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/malpou/unusedsqlc"
)

type CLIOptions struct {
	Dir             string
	OutputFormat    string
	ExcludeQueries  string
	ExcludePatterns string
	Verbose         bool
}

type JSONOutput struct {
	Issues []JSONIssue `json:"issues"`
	Count  int         `json:"count"`
}

type JSONIssue struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Query   string `json:"query"`
	Message string `json:"message"`
}

func main() {
	opts := parseFlags()
	
	if err := run(opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parseFlags() *CLIOptions {
	opts := &CLIOptions{}
	
	flag.StringVar(&opts.Dir, "dir", ".", "Directory to analyze")
	flag.StringVar(&opts.OutputFormat, "format", "text", "Output format (text or json)")
	flag.StringVar(&opts.ExcludeQueries, "exclude", "", "Comma-separated list of query names to exclude")
	flag.StringVar(&opts.ExcludePatterns, "exclude-patterns", "", "Comma-separated list of query patterns to exclude (supports wildcards)")
	flag.BoolVar(&opts.Verbose, "verbose", false, "Enable verbose output")
	
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Find unused SQLc queries in your Go code.\n")
		fmt.Fprintf(os.Stderr, "Automatically detects query locations from sqlc.yaml if present.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s                                      # Analyze current directory\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -dir ./pkg/db                        # Analyze specific directory\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -format json                         # Output as JSON\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -exclude GetUser,GetPost             # Exclude specific queries\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -exclude-patterns 'Test*,*Internal'  # Exclude query patterns\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nNote: If sqlc.yaml is found, query locations are read from it automatically.\n")
	}
	
	flag.Parse()
	
	return opts
}

func run(opts *CLIOptions) error {
	config := unusedsqlc.DefaultConfig()
	
	if opts.ExcludeQueries != "" {
		excludes := strings.Split(opts.ExcludeQueries, ",")
		for i := range excludes {
			excludes[i] = strings.TrimSpace(excludes[i])
		}
		config.ExcludeQueries = excludes
	}
	
	if opts.ExcludePatterns != "" {
		patterns := strings.Split(opts.ExcludePatterns, ",")
		for i := range patterns {
			patterns[i] = strings.TrimSpace(patterns[i])
		}
		config.ExcludePatterns = patterns
	}
	
	absDir, err := filepath.Abs(opts.Dir)
	if err != nil {
		return fmt.Errorf("resolving directory: %w", err)
	}
	
	if opts.Verbose {
		fmt.Fprintf(os.Stderr, "Analyzing directory: %s\n", absDir)
	}
	
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, absDir, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("parsing Go files: %w", err)
	}
	
	var files []*ast.File
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			files = append(files, file)
		}
	}
	
	if opts.Verbose {
		fmt.Fprintf(os.Stderr, "Found %d Go files\n", len(files))
	}
	
	linter := unusedsqlc.New(config)
	messages, err := linter.Run(files, fset, absDir)
	if err != nil {
		return fmt.Errorf("running linter: %w", err)
	}
	
	if opts.OutputFormat == "json" {
		return outputJSON(messages)
	}
	
	return outputText(messages, opts.Verbose)
}

func outputJSON(messages []unusedsqlc.Message) error {
	output := JSONOutput{
		Issues: make([]JSONIssue, 0, len(messages)),
		Count:  len(messages),
	}
	
	for _, msg := range messages {
		queryName := extractQueryName(msg.Message)
		
		issue := JSONIssue{
			File:    msg.Pos.Filename,
			Line:    msg.Pos.Line,
			Query:   queryName,
			Message: msg.Message,
		}
		output.Issues = append(output.Issues, issue)
	}
	
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}

func outputText(messages []unusedsqlc.Message, verbose bool) error {
	if len(messages) == 0 {
		if verbose {
			fmt.Println("✓ No unused SQLc queries found")
		}
		return nil
	}
	
	fmt.Printf("Found %d unused SQLc %s:\n\n", len(messages), pluralize(len(messages), "query", "queries"))
	
	for _, msg := range messages {
		fmt.Printf("%s:%d: %s\n", msg.Pos.Filename, msg.Pos.Line, msg.Message)
	}
	
	os.Exit(1)
	return nil
}

func extractQueryName(message string) string {
	if idx := strings.Index(message, `unused sqlc query "`); idx >= 0 {
		start := idx + len(`unused sqlc query "`)
		end := strings.Index(message[start:], `"`)
		if end > 0 {
			return message[start : start+end]
		}
	}
	return ""
}

func pluralize(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}