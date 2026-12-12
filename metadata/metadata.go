// Package metadata reads the mod metadata of the supported paradox games.
//
// Victoria 3 and Europa Universalis V describe a mod in `.metadata/metadata.json`,
// while Crusader Kings III uses a `descriptor.mod` file in the mod root.
package metadata

import (
	"bytes"
	"fmt"
	"os"
)

// Steam app ids of the supported games
const (
	Victoria3          uint = 529340
	EuropaUniversalis5 uint = 3450310
	CrusaderKings3     uint = 1158310
)

type Format int

const (
	FormatJson       Format = iota // .metadata/metadata.json
	FormatDescriptor               // descriptor.mod
)

type Metadata struct {
	Name    string
	Version string
	Tags    []string
	// RemoteFileId is the workshop id stored in the metadata (only descriptor.mod files support this)
	RemoteFileId uint64
	Format       Format
	// Path of the file the metadata was read from
	Path string
}

// FormatForGame returns the metadata format used by the given steam app id
func FormatForGame(game uint) Format {
	if game == CrusaderKings3 {
		return FormatDescriptor
	}
	return FormatJson
}

// Load reads the metadata of the mod in directory using the format of the given game
func Load(game uint, directory string) (*Metadata, error) {
	switch FormatForGame(game) {
	case FormatDescriptor:
		return loadDescriptor(directory)
	default:
		return loadJson(directory)
	}
}

// SupportsRemoteFileId reports whether the workshop id is persisted in the metadata file
func (m *Metadata) SupportsRemoteFileId() bool {
	return m.Format == FormatDescriptor
}

// SaveRemoteFileId writes the workshop id into the metadata file, if the format supports it
func (m *Metadata) SaveRemoteFileId(identifier uint64) error {
	if !m.SupportsRemoteFileId() {
		return nil
	}
	content, err := os.ReadFile(m.Path)
	if err != nil {
		return fmt.Errorf("failed to read descriptor file: %w", err)
	}
	err = os.WriteFile(m.Path, setDescriptorRemoteFileId(content, identifier), 0644)
	if err != nil {
		return fmt.Errorf("failed to write descriptor file: %w", err)
	}
	m.RemoteFileId = identifier
	return nil
}

var utf8Bom = []byte{0xEF, 0xBB, 0xBF}

func stripBom(content []byte) []byte {
	return bytes.TrimPrefix(content, utf8Bom)
}
