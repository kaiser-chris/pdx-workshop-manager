package metadata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type jsonMetadata struct {
	Name    string   `json:"name"`
	Version string   `json:"version"`
	Tags    []string `json:"tags"`
}

func loadJson(directory string) (*Metadata, error) {
	path := filepath.Join(directory, ".metadata", "metadata.json")
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open metadata file: %w", err)
	}

	var parsed jsonMetadata
	err = json.Unmarshal(stripBom(content), &parsed)
	if err != nil {
		return nil, fmt.Errorf("failed to parse metadata file: %w", err)
	}

	return &Metadata{
		Name:    parsed.Name,
		Version: parsed.Version,
		Tags:    parsed.Tags,
		Format:  FormatJson,
		Path:    path,
	}, nil
}
