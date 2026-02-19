package loader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFile_ValidYAML(t *testing.T) {
	tl, err := LoadFile("../../testdata/valid_tool.yaml")
	if err != nil {
		t.Fatalf("LoadFile() error: %v", err)
	}
	if tl.Name != "valid-tool" {
		t.Errorf("expected name valid-tool, got %s", tl.Name)
	}
	if tl.Category != "testing" {
		t.Errorf("expected category testing, got %s", tl.Category)
	}
	if len(tl.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(tl.Tags))
	}
}

func TestLoadFile_InvalidYAML(t *testing.T) {
	_, err := LoadFile("../../testdata/invalid_tool.yaml")
	if err == nil {
		t.Fatal("expected error for invalid tool file")
	}
}

func TestLoadFile_MissingFile(t *testing.T) {
	_, err := LoadFile("../../testdata/nonexistent.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadFile_UnsupportedExt(t *testing.T) {
	_, err := LoadFile("../../testdata/schemas/.gitkeep")
	if err == nil {
		t.Fatal("expected error for unsupported extension")
	}
}

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()

	content := []byte(`name: temp-tool
description: A temporary tool
category: temp
tags: [temp]
parameters:
  type: object
  properties:
    x:
      type: string
`)
	if err := os.WriteFile(filepath.Join(dir, "tool.yaml"), content, 0o644); err != nil {
		t.Fatal(err)
	}

	tools, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir() error: %v", err)
	}
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(tools))
	}
	if tools[0].Name != "temp-tool" {
		t.Errorf("expected name temp-tool, got %s", tools[0].Name)
	}
}

func TestLoadDir_InvalidDir(t *testing.T) {
	_, err := LoadDir("/nonexistent/path")
	if err == nil {
		t.Fatal("expected error for invalid directory")
	}
}

func TestLoadFile_JSON(t *testing.T) {
	dir := t.TempDir()
	content := []byte(`{"name":"json-tool","description":"JSON tool","category":"test","tags":["json"],"parameters":{"type":"object","properties":{"x":{"type":"string"}}}}`)
	path := filepath.Join(dir, "tool.json")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	tl, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile() JSON error: %v", err)
	}
	if tl.Name != "json-tool" {
		t.Errorf("expected json-tool, got %s", tl.Name)
	}
}
