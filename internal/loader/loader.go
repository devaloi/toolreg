// Package loader loads tool definitions from YAML and JSON files.
package loader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/devaloi/toolreg/internal/schema"
	"github.com/devaloi/toolreg/internal/tool"
	"gopkg.in/yaml.v3"
)

// toolDef mirrors the YAML/JSON file format for a tool definition.
type toolDef struct {
	Name        string         `yaml:"name" json:"name"`
	Description string         `yaml:"description" json:"description"`
	Category    string         `yaml:"category" json:"category"`
	Tags        []string       `yaml:"tags" json:"tags"`
	Parameters  *schema.Schema `yaml:"parameters" json:"parameters"`
}

// LoadFile reads a single YAML or JSON file and returns a Tool.
func LoadFile(path string) (*tool.Tool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	var def toolDef
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &def); err != nil {
			return nil, fmt.Errorf("parsing YAML %s: %w", path, err)
		}
	case ".json":
		if err := json.Unmarshal(data, &def); err != nil {
			return nil, fmt.Errorf("parsing JSON %s: %w", path, err)
		}
	default:
		return nil, fmt.Errorf("unsupported file extension %q", ext)
	}

	if err := validateDef(&def); err != nil {
		return nil, fmt.Errorf("validating %s: %w", path, err)
	}

	return &tool.Tool{
		Name:        def.Name,
		Description: def.Description,
		Category:    def.Category,
		Tags:        def.Tags,
		Parameters:  def.Parameters,
	}, nil
}

// LoadDir reads all .yaml, .yml, and .json files from a directory.
func LoadDir(dir string) ([]tool.Tool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading directory %s: %w", dir, err)
	}

	var tools []tool.Tool
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yaml" && ext != ".yml" && ext != ".json" {
			continue
		}

		t, err := LoadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		tools = append(tools, *t)
	}
	return tools, nil
}

func validateDef(def *toolDef) error {
	if def.Name == "" {
		return fmt.Errorf("name is required")
	}
	if def.Description == "" {
		return fmt.Errorf("description is required")
	}
	if def.Parameters == nil {
		return fmt.Errorf("parameters schema is required")
	}
	if def.Parameters.Type != schema.TypeObject {
		return fmt.Errorf("parameters must be type object")
	}
	return nil
}
