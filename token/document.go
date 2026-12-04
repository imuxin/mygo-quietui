package token

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Document preserves the declaration order of named sets and themes. Within a
// theme, later sets override earlier paths before any aliases are evaluated.
type Document struct {
	Sets   []Set          `json:"sets"`
	Themes []ThemeBinding `json:"themes"`
}

// Set names a collection of tokens indexed by dotted DTCG paths.
type Set struct {
	Name   string   `json:"name"`
	Tokens TokenSet `json:"tokens"`
}

type TokenSet map[string]TokenEntry

// TokenEntry holds a JSON-compatible DTCG value. A whole string such as
// "{colors.primary}" refers to another token, including inside a composite.
type TokenEntry struct {
	Type  string `json:"$type,omitempty"`
	Value any    `json:"$value"`
}

type ThemeBinding struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Group string   `json:"group"`
	Mode  Mode     `json:"mode"`
	Style Style    `json:"style,omitempty"`
	Sets  []string `json:"sets"`
}

// Resolve returns a fresh set of resolved values for the selected theme. An
// empty ID selects the sole theme of a single-theme document.
func (d Document) Resolve(id string) (TokenSet, error) {
	binding, err := d.binding(id)
	if err != nil {
		return nil, err
	}
	return d.resolve(binding)
}

func (d Document) binding(id string) (ThemeBinding, error) {
	if err := d.checkNames(); err != nil {
		return ThemeBinding{}, err
	}
	if id == "" && len(d.Themes) == 1 {
		return d.Themes[0], nil
	}
	for _, binding := range d.Themes {
		if binding.ID == id {
			return binding, nil
		}
	}
	return ThemeBinding{}, fmt.Errorf("unknown theme %q", id)
}

func (d Document) checkNames() error {
	if len(d.Sets) == 0 {
		return fmt.Errorf("document has no token sets")
	}
	names := make(map[string]bool)
	for _, set := range d.Sets {
		if strings.TrimSpace(set.Name) == "" || names[set.Name] {
			return fmt.Errorf("empty or duplicate set name %q", set.Name)
		}
		names[set.Name] = true
	}
	ids := make(map[string]bool)
	for _, binding := range d.Themes {
		if strings.TrimSpace(binding.ID) == "" || ids[binding.ID] {
			return fmt.Errorf("empty or duplicate theme ID %q", binding.ID)
		}
		ids[binding.ID] = true
	}
	return nil
}

// Validate checks every binding and checks unbound sets individually.
func (d Document) Validate() error {
	if err := d.checkNames(); err != nil {
		return err
	}
	used := make(map[string]bool)
	for _, binding := range d.Themes {
		entries, err := d.resolve(binding)
		if err != nil {
			return err
		}
		if _, err := themeFromEntries(binding, entries); err != nil {
			return err
		}
		for _, name := range binding.Sets {
			used[name] = true
		}
	}
	for _, set := range d.Sets {
		if !used[set.Name] {
			if _, err := resolveEntries(set.Tokens); err != nil {
				return fmt.Errorf("set %q: %w", set.Name, err)
			}
		}
	}
	return nil
}

func (d Document) resolve(binding ThemeBinding) (TokenSet, error) {
	if len(binding.Sets) == 0 {
		return nil, fmt.Errorf("theme %q has no sets", binding.ID)
	}
	merged := make(TokenSet)
	for _, name := range binding.Sets {
		i := slices.IndexFunc(d.Sets, func(s Set) bool { return s.Name == name })
		if i < 0 {
			return nil, fmt.Errorf("theme %q: missing set %q", binding.ID, name)
		}
		for path, entry := range d.Sets[i].Tokens {
			if entry.Type == "" {
				entry.Type = merged[path].Type
			}
			merged[path] = entry
		}
	}
	resolved, err := resolveEntries(merged)
	if err != nil {
		return nil, fmt.Errorf("theme %q: %w", binding.ID, err)
	}
	return resolved, nil
}

type resolver struct {
	entries, resolved TokenSet
	stack             []string
}

func resolveEntries(entries TokenSet) (TokenSet, error) {
	r := resolver{entries: entries, resolved: make(TokenSet, len(entries))}
	for _, path := range slices.Sorted(maps.Keys(entries)) {
		if err := entries.checkPath(path); err != nil {
			return nil, err
		}
		if _, err := r.token(path); err != nil {
			return nil, err
		}
	}
	return r.resolved, nil
}

func (r *resolver) token(path string) (TokenEntry, error) {
	if entry, ok := r.resolved[path]; ok {
		return entry, nil
	}
	if i := slices.Index(r.stack, path); i >= 0 {
		return TokenEntry{}, fmt.Errorf("alias cycle: %s -> %s", strings.Join(r.stack[i:], " -> "), path)
	}
	entry, ok := r.entries[path]
	if !ok {
		return TokenEntry{}, fmt.Errorf("missing reference %q from %s", path, strings.Join(r.stack, " -> "))
	}
	r.stack = append(r.stack, path)
	defer func() { r.stack = r.stack[:len(r.stack)-1] }()
	value, err := jsonValue(entry.Value)
	if err != nil {
		return TokenEntry{}, fmt.Errorf("token %q: %w", path, err)
	}
	if ref, ok := alias(value); ok {
		target, err := r.token(ref)
		if err != nil {
			return TokenEntry{}, err
		}
		if entry.Type != "" && entry.Type != target.Type {
			return TokenEntry{}, fmt.Errorf("token %q of type %q refers to %q of type %q", path, entry.Type, ref, target.Type)
		}
		entry = target
	} else {
		entry.Value, err = r.value(value)
		if err != nil {
			return TokenEntry{}, err
		}
	}
	r.resolved[path] = entry
	return entry, nil
}

func alias(value any) (string, bool) {
	s, ok := value.(string)
	if !ok || len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return "", false
	}
	path := s[1 : len(s)-1]
	return path, !strings.ContainsAny(path, "{}")
}

// The tree belongs to this resolution, so composites can be filled in place.
func (r *resolver) value(value any) (any, error) {
	if ref, ok := alias(value); ok {
		entry, err := r.token(ref)
		return entry.Value, err
	}
	switch v := value.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			item, err := r.value(v[key])
			if err != nil {
				return nil, err
			}
			v[key] = item
		}
	case []any:
		for i, item := range v {
			resolved, err := r.value(item)
			if err != nil {
				return nil, err
			}
			v[i] = resolved
		}
	}
	return value, nil
}
