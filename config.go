package unusedsqlc

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config contains configuration options for the linter.
type Config struct {
	ExcludeQueries   []string // Query names to exclude from reporting
	ExcludePatterns  []string // Query patterns to exclude (supports wildcards)
	IgnoreGenerated  bool     // Whether to ignore generated files
	GolangciLintMode bool     // Enable golangci-lint compatibility mode for position reporting
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		ExcludeQueries:   []string{},
		ExcludePatterns:  []string{},
		IgnoreGenerated:  true,
		GolangciLintMode: false,
	}
}

// IsQueryExcluded checks if a query should be excluded based on exact matches or patterns.
func (c *Config) IsQueryExcluded(queryName string) bool {
	for _, excluded := range c.ExcludeQueries {
		if queryName == excluded {
			return true
		}
	}

	for _, pattern := range c.ExcludePatterns {
		if matchPattern(pattern, queryName) {
			return true
		}
	}

	return false
}

// matchPattern implements simple pattern matching with * wildcard.
func matchPattern(pattern, str string) bool {
	if !strings.Contains(pattern, "*") {
		return pattern == str
	}

	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(pattern, "*") {
		contains := strings.Trim(pattern, "*")
		return strings.Contains(str, contains)
	}

	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(str, prefix)
	}

	if strings.HasPrefix(pattern, "*") {
		suffix := strings.TrimPrefix(pattern, "*")
		return strings.HasSuffix(str, suffix)
	}

	parts := strings.Split(pattern, "*")
	if len(parts) == 2 {
		return strings.HasPrefix(str, parts[0]) && strings.HasSuffix(str, parts[1])
	}

	return false
}

// SQLCConfig represents the structure of sqlc.yaml configuration.
type SQLCConfig struct {
	Version string      `yaml:"version"`
	SQL     []SQLConfig `yaml:"sql"`
}

// SQLConfig represents a single SQL configuration entry.
type SQLConfig struct {
	Schema  interface{} `yaml:"schema"`  // Can be string or []string
	Queries interface{} `yaml:"queries"` // Can be string or []string
	Engine  string      `yaml:"engine"`
	Gen     GenConfig   `yaml:"gen"`
}

// GenConfig represents the code generation configuration.
type GenConfig struct {
	Go *GoConfig `yaml:"go,omitempty"`
}

// GoConfig represents Go-specific generation configuration.
type GoConfig struct {
	Package    string `yaml:"package"`
	Out        string `yaml:"out"`
	SQLPackage string `yaml:"sql_package"`
}

// LoadSQLCConfig loads and parses the sqlc.yaml configuration file from the given directory.
func LoadSQLCConfig(dir string) (*SQLCConfig, error) {
	configPath := filepath.Join(dir, "sqlc.yaml")

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		configPath = filepath.Join(dir, "sqlc.yml")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config SQLCConfig
	if unmarshalErr := yaml.Unmarshal(data, &config); unmarshalErr != nil {
		return nil, unmarshalErr
	}

	return &config, nil
}

// GetQueryFiles returns all query file paths from the SQLCConfig.
func (c *SQLCConfig) GetQueryFiles(baseDir string) []string {
	var queryFiles []string

	for _, sql := range c.SQL {
		switch v := sql.Queries.(type) {
		case string:
			queryFiles = append(queryFiles, filepath.Join(baseDir, v))
		case []interface{}:
			for _, q := range v {
				if str, ok := q.(string); ok {
					queryFiles = append(queryFiles, filepath.Join(baseDir, str))
				}
			}
		}
	}

	return queryFiles
}

// HasSQLCConfig checks if a sqlc.yaml or sqlc.yml file exists in the directory.
func HasSQLCConfig(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, "sqlc.yaml")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(dir, "sqlc.yml")); err == nil {
		return true
	}
	return false
}
