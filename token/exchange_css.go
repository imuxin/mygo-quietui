package token

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// CSSExporter emits :root for a single theme, or one data-theme selector per
// binding in declaration order. Dotted paths become CSS custom properties.
type CSSExporter struct{}

func (CSSExporter) Export(doc Document, w io.Writer) error {
	if err := doc.checkNames(); err != nil {
		return err
	}
	if len(doc.Themes) == 0 {
		return fmt.Errorf("CSS export requires a theme binding")
	}
	var css strings.Builder
	for _, binding := range doc.Themes {
		entries, err := doc.resolve(binding)
		if err != nil {
			return err
		}
		if len(doc.Themes) == 1 {
			css.WriteString(":root {\n")
		} else {
			fmt.Fprintf(&css, "[data-theme=%s] {\n", cssString(binding.ID))
		}
		names := make(map[string]string, len(entries))
		for _, path := range slices.Sorted(maps.Keys(entries)) {
			name := cssProperty(path)
			if other, exists := names[name]; exists {
				return fmt.Errorf("tokens %q and %q both map to CSS property %q", other, path, name)
			}
			names[name] = path
			value, err := cssValue(entries[path])
			if err != nil {
				return fmt.Errorf("theme %q token %q: %w", binding.ID, path, err)
			}
			fmt.Fprintf(&css, "  %s: %s;\n", name, value)
		}
		css.WriteString("}\n")
	}
	_, err := io.WriteString(w, css.String())
	return err
}

func cssValue(entry TokenEntry) (string, error) {
	switch entry.Type {
	case "color":
		c, err := readColor(entry.Value)
		return cssColor(c), err
	case "dimension", "duration":
		units := []string{"px", "rem"}
		if entry.Type == "duration" {
			units = []string{"ms", "s"}
		}
		q, err := readQuantity(entry.Value, units...)
		return q.Value.String() + q.Unit, err
	case "shadow":
		layers, ok := entry.Value.([]any)
		if !ok {
			layers = []any{entry.Value}
		}
		var parts []string
		for _, layer := range layers {
			s, err := readShadow(layer)
			if err != nil {
				return "", err
			}
			parts = append(parts, fmt.Sprintf("%gpx %gpx %gpx %gpx %s", s.X, s.Y, s.Blur, s.Spread, cssColor(s.Color)))
		}
		if len(parts) == 0 {
			return "none", nil
		}
		return strings.Join(parts, ", "), nil
	case "number":
		if n, ok := entry.Value.(json.Number); ok {
			return n.String(), nil
		}
	case "string", "":
		if s, ok := entry.Value.(string); ok {
			return cssString(s), nil
		}
	}
	return "", fmt.Errorf("unsupported CSS %q value %v", entry.Type, entry.Value)
}

func cssColor(c Color) string {
	if c.Space == SpaceOKLCH {
		return fmt.Sprintf("oklch(%g %g %g / %g)", c.C1, c.C2, c.C3, c.A)
	}
	return fmt.Sprintf("color(srgb %g %g %g / %g)", c.C1, c.C2, c.C3, c.A)
}

func cssString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		if r == '"' || r == '\\' || unicode.IsControl(r) {
			fmt.Fprintf(&b, "\\%x ", r)
		} else {
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func cssProperty(path string) string {
	var b strings.Builder
	b.WriteString("--")
	var prev rune
	for _, r := range path {
		switch {
		case r == '.':
			b.WriteByte('-')
		case unicode.IsUpper(r):
			if unicode.IsLower(prev) || unicode.IsDigit(prev) {
				b.WriteByte('-')
			}
			b.WriteRune(unicode.ToLower(r))
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, "\\%x ", r)
		}
		prev = r
	}
	return b.String()
}
