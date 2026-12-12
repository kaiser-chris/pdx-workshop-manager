package metadata

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// DescriptorFileName is the name of the descriptor file inside the mod folder (Crusader Kings III)
const DescriptorFileName = "descriptor.mod"

// descriptorValue is either a single value or a list of values
type descriptorValue struct {
	Value  string
	List   []string
	IsList bool
}

func loadDescriptor(directory string) (*Metadata, error) {
	path := filepath.Join(directory, DescriptorFileName)
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open descriptor file: %w", err)
	}

	values, err := parseDescriptor(string(stripBom(content)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse descriptor file %s: %w", path, err)
	}

	metadata := &Metadata{
		Format: FormatDescriptor,
		Path:   path,
	}
	if value, ok := values["name"]; ok && !value.IsList {
		metadata.Name = value.Value
	}
	if value, ok := values["version"]; ok && !value.IsList {
		metadata.Version = value.Value
	}
	if value, ok := values["tags"]; ok && value.IsList {
		metadata.Tags = value.List
	}
	if value, ok := values["remote_file_id"]; ok && !value.IsList && value.Value != "" {
		identifier, err := strconv.ParseUint(value.Value, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid remote_file_id %q in descriptor file %s: %w", value.Value, path, err)
		}
		metadata.RemoteFileId = identifier
	}

	if metadata.Name == "" {
		return nil, fmt.Errorf("descriptor file %s has no name", path)
	}

	return metadata, nil
}

type tokenKind int

const (
	tokenWord tokenKind = iota
	tokenString
	tokenEquals
	tokenOpen
	tokenClose
)

type token struct {
	kind  tokenKind
	value string
}

func tokenizeDescriptor(content string) ([]token, error) {
	tokens := make([]token, 0)
	for i := 0; i < len(content); {
		char := content[i]
		switch {
		case char == ' ' || char == '\t' || char == '\r' || char == '\n':
			i++
		case char == '#':
			for i < len(content) && content[i] != '\n' {
				i++
			}
		case char == '=':
			tokens = append(tokens, token{kind: tokenEquals})
			i++
		case char == '{':
			tokens = append(tokens, token{kind: tokenOpen})
			i++
		case char == '}':
			tokens = append(tokens, token{kind: tokenClose})
			i++
		case char == '"':
			var builder strings.Builder
			i++
			closed := false
			for i < len(content) {
				if content[i] == '\\' && i+1 < len(content) {
					builder.WriteByte(content[i+1])
					i += 2
					continue
				}
				if content[i] == '"' {
					closed = true
					i++
					break
				}
				builder.WriteByte(content[i])
				i++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated string")
			}
			tokens = append(tokens, token{kind: tokenString, value: builder.String()})
		default:
			start := i
			for i < len(content) && !strings.ContainsRune(" \t\r\n#={}\"", rune(content[i])) {
				i++
			}
			tokens = append(tokens, token{kind: tokenWord, value: content[start:i]})
		}
	}
	return tokens, nil
}

// parseDescriptor parses the top level `key=value` and `key={ ... }` entries of a .mod file.
// Nested blocks inside lists are skipped.
func parseDescriptor(content string) (map[string]descriptorValue, error) {
	tokens, err := tokenizeDescriptor(content)
	if err != nil {
		return nil, err
	}

	values := make(map[string]descriptorValue)
	for i := 0; i < len(tokens); {
		key := tokens[i]
		if key.kind != tokenWord && key.kind != tokenString {
			return nil, fmt.Errorf("expected key but found unexpected token")
		}
		if i+2 >= len(tokens) || tokens[i+1].kind != tokenEquals {
			return nil, fmt.Errorf("expected '=' after key %q", key.value)
		}
		i += 2

		value := tokens[i]
		switch value.kind {
		case tokenWord, tokenString:
			values[key.value] = descriptorValue{Value: value.value}
			i++
		case tokenOpen:
			list := make([]string, 0)
			depth := 1
			i++
			for i < len(tokens) && depth > 0 {
				switch tokens[i].kind {
				case tokenOpen:
					depth++
				case tokenClose:
					depth--
				case tokenWord, tokenString:
					if depth == 1 && (i+1 >= len(tokens) || tokens[i+1].kind != tokenEquals) {
						list = append(list, tokens[i].value)
					}
				}
				i++
			}
			if depth > 0 {
				return nil, fmt.Errorf("unterminated list for key %q", key.value)
			}
			values[key.value] = descriptorValue{List: list, IsList: true}
		default:
			return nil, fmt.Errorf("expected value for key %q", key.value)
		}
	}
	return values, nil
}

var remoteFileIdPattern = regexp.MustCompile(`(?m)^([ \t]*)remote_file_id[ \t]*=[ \t]*("[^"\r\n]*"|[^\s#]*)`)

// setDescriptorRemoteFileId replaces or appends the remote_file_id entry while keeping the rest of the file untouched
func setDescriptorRemoteFileId(content []byte, identifier uint64) []byte {
	entry := fmt.Sprintf(`remote_file_id="%d"`, identifier)

	if remoteFileIdPattern.Match(content) {
		replaced := false
		return remoteFileIdPattern.ReplaceAllFunc(content, func(match []byte) []byte {
			if replaced {
				return match
			}
			replaced = true
			indent := remoteFileIdPattern.FindSubmatch(match)[1]
			return append(append([]byte{}, indent...), entry...)
		})
	}

	newline := []byte("\n")
	if bytes.Contains(content, []byte("\r\n")) {
		newline = []byte("\r\n")
	}
	result := append([]byte{}, content...)
	if len(result) > 0 && !bytes.HasSuffix(result, []byte("\n")) {
		result = append(result, newline...)
	}
	result = append(result, entry...)
	return append(result, newline...)
}
