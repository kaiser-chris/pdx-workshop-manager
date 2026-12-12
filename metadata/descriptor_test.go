package metadata

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const exampleDescriptor = "\xEF\xBB\xBF# comment line\r\n" +
	"version=\"0.0.1\"\r\n" +
	"tags={\r\n\t\"Culture\"\r\n\t\"Decisions\" # inline comment\r\n\t\"Fixes\"\r\n}\r\n" +
	"name=\"My \\\"Mod\\\"\"\r\n" +
	"supported_version=\"1.21.*\"\r\n" +
	"dependencies={ \"Other Mod\" }\r\n" +
	"picture=\"thumbnail.png\"\r\n"

func writeDescriptor(t *testing.T, content string) string {
	t.Helper()
	directory := t.TempDir()
	err := os.WriteFile(filepath.Join(directory, DescriptorFileName), []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}
	return directory
}

func TestLoadDescriptor(t *testing.T) {
	directory := writeDescriptor(t, exampleDescriptor)

	metadata, err := Load(CrusaderKings3, directory)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Name != `My "Mod"` {
		t.Errorf("unexpected name %q", metadata.Name)
	}
	if metadata.Version != "0.0.1" {
		t.Errorf("unexpected version %q", metadata.Version)
	}
	if !reflect.DeepEqual(metadata.Tags, []string{"Culture", "Decisions", "Fixes"}) {
		t.Errorf("unexpected tags %v", metadata.Tags)
	}
	if metadata.RemoteFileId != 0 {
		t.Errorf("unexpected remote file id %d", metadata.RemoteFileId)
	}
	if !metadata.SupportsRemoteFileId() {
		t.Error("descriptor should support remote file id")
	}
}

func TestSaveRemoteFileIdAppendsAndReplaces(t *testing.T) {
	directory := writeDescriptor(t, exampleDescriptor)

	metadata, err := Load(CrusaderKings3, directory)
	if err != nil {
		t.Fatal(err)
	}

	if err := metadata.SaveRemoteFileId(2220762808); err != nil {
		t.Fatal(err)
	}
	content, _ := os.ReadFile(metadata.Path)
	expected := exampleDescriptor + "remote_file_id=\"2220762808\"\r\n"
	if string(content) != expected {
		t.Errorf("unexpected content after append:\n%q", content)
	}

	reloaded, err := Load(CrusaderKings3, directory)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.RemoteFileId != 2220762808 {
		t.Errorf("unexpected remote file id %d", reloaded.RemoteFileId)
	}

	if err := reloaded.SaveRemoteFileId(42); err != nil {
		t.Fatal(err)
	}
	content, _ = os.ReadFile(metadata.Path)
	expected = exampleDescriptor + "remote_file_id=\"42\"\r\n"
	if string(content) != expected {
		t.Errorf("unexpected content after replace:\n%q", content)
	}
}

func TestSetRemoteFileIdUnquotedWithoutTrailingNewline(t *testing.T) {
	result := setDescriptorRemoteFileId([]byte("name=\"a\"\n  remote_file_id = 123 # id\nversion=\"1\""), 456)
	expected := "name=\"a\"\n  remote_file_id=\"456\" # id\nversion=\"1\""
	if string(result) != expected {
		t.Errorf("unexpected result %q", result)
	}

	result = setDescriptorRemoteFileId([]byte("name=\"a\""), 7)
	if string(result) != "name=\"a\"\nremote_file_id=\"7\"\n" {
		t.Errorf("unexpected result %q", result)
	}
}

func TestLoadJsonMetadata(t *testing.T) {
	directory := t.TempDir()
	if err := os.MkdirAll(filepath.Join(directory, ".metadata"), 0755); err != nil {
		t.Fatal(err)
	}
	content := "\xEF\xBB\xBF{\"name\":\"Json Mod\",\"version\":\"1.0.1\",\"tags\":[\"Gameplay\"]}"
	if err := os.WriteFile(filepath.Join(directory, ".metadata", "metadata.json"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	metadata, err := Load(Victoria3, directory)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.Name != "Json Mod" || metadata.Version != "1.0.1" || len(metadata.Tags) != 1 {
		t.Errorf("unexpected metadata %+v", metadata)
	}
	if metadata.SupportsRemoteFileId() {
		t.Error("json metadata should not support remote file id")
	}
	if err := metadata.SaveRemoteFileId(1); err != nil {
		t.Fatal(err)
	}
}

func TestParseDescriptorErrors(t *testing.T) {
	for _, content := range []string{"name=\"unterminated", "tags={ \"a\"", "name", "= \"a\""} {
		if _, err := parseDescriptor(content); err == nil {
			t.Errorf("expected error for %q", content)
		}
	}
}
