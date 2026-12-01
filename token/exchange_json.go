package token

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

// Exporter and Importer exchange a document independently of its destination.
type Exporter interface {
	Export(Document, io.Writer) error
}

type Importer interface {
	Import(io.Reader) (Document, error)
}

// JSONExporter preserves the named sets, bindings and unresolved aliases.
type JSONExporter struct{}

func (JSONExporter) Export(doc Document, w io.Writer) error {
	if err := doc.Validate(); err != nil {
		return err
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}

// JSONImporter reads and validates one document containing DTCG token trees.
type JSONImporter struct{}

func (JSONImporter) Import(r io.Reader) (Document, error) {
	decoder := json.NewDecoder(r)
	var doc Document
	if err := decoder.Decode(&doc); err != nil {
		return Document{}, err
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return Document{}, fmt.Errorf("unexpected data after token document")
	}
	if err := doc.Validate(); err != nil {
		return Document{}, err
	}
	return doc, nil
}

func (set TokenSet) checkPath(path string) error {
	prefix := ""
	for part := range strings.SplitSeq(path, ".") {
		if part == "" || strings.HasPrefix(part, "$") || strings.ContainsAny(part, "{}") {
			return fmt.Errorf("invalid token path %q", path)
		}
		if prefix != "" {
			if _, leaf := set[prefix]; leaf {
				return fmt.Errorf("token %q uses token %q as a group", path, prefix)
			}
			prefix += "."
		}
		prefix += part
	}
	return nil
}

// MarshalJSON represents the flat token paths as nested DTCG groups.
func (set TokenSet) MarshalJSON() ([]byte, error) {
	root := map[string]any{}
	for _, path := range slices.Sorted(maps.Keys(set)) {
		if err := set.checkPath(path); err != nil {
			return nil, err
		}
		group := root
		parts := strings.Split(path, ".")
		for _, key := range parts[:len(parts)-1] {
			child, ok := group[key].(map[string]any)
			if !ok {
				child = map[string]any{}
				group[key] = child
			}
			group = child
		}
		group[parts[len(parts)-1]] = set[path]
	}
	return json.Marshal(root)
}

// UnmarshalJSON flattens groups and applies the closest enclosing $type.
func (set *TokenSet) UnmarshalJSON(data []byte) error {
	var root map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&root); err != nil {
		return err
	}
	flat := make(TokenSet)
	if err := flat.readGroup(root, "", ""); err != nil {
		return err
	}
	*set = flat
	return nil
}

func (set TokenSet) readGroup(group map[string]any, path, kind string) error {
	if group == nil {
		return fmt.Errorf("expected a DTCG group at %q", path)
	}
	if raw, ok := group["$type"]; ok {
		kind, ok = raw.(string)
		if !ok || kind == "" {
			return fmt.Errorf("invalid $type at %q", path)
		}
	}
	value, leaf := group["$value"]
	for _, key := range slices.Sorted(maps.Keys(group)) {
		if strings.HasPrefix(key, "$") {
			continue
		}
		if leaf {
			return fmt.Errorf("token %q has both $value and child %q", path, key)
		}
		childPath := key
		if path != "" {
			childPath = path + "." + key
		}
		child, _ := group[key].(map[string]any)
		if err := set.readGroup(child, childPath, kind); err != nil {
			return err
		}
	}
	if leaf {
		if _, exists := set[path]; exists {
			return fmt.Errorf("duplicate token %q", path)
		}
		set[path] = TokenEntry{Type: kind, Value: value}
	}
	return nil
}

// Convert Go numbers and composite literals to a private JSON value tree. Keep
// the decimal spelling so even the longest time.Duration is exact in transit.
func jsonValue(value any) (any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var result any
	err = decoder.Decode(&result)
	return result, err
}
