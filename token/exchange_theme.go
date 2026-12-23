package token

import (
	"encoding/json"
	"fmt"
	"iter"
	"math/big"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	codeBlockGeometryPath = "geo.codeBlock."
	menuGeometryPath      = "geo.menu."
	popoverGeometryPath   = "geo.popover."
	segmentGeometryPath   = "geo.segment."
)

// ThemeToDocument exports a theme as a base set with one binding. Colors retain
// their color space. Unset colors, fonts, code-block layout, menu layout and shadow layers are omitted.
func ThemeToDocument(t *Theme) Document {
	if t == nil {
		return Document{}
	}
	set := Set{Name: "base", Tokens: make(TokenSet)}
	hasCodeLayout := t.Geo.CodeBlock != (CodeBlockGeometry{})
	hasMenuLayout := t.Geo.Menu != (MenuGeometry{})
	hasPopover := t.Geo.Popover != (PopoverGeometry{})
	hasSegments := t.Geo.Segment != (SegmentGeometry{})
	for path, field := range themeFields(t) {
		if !hasCodeLayout && strings.HasPrefix(path, codeBlockGeometryPath) {
			continue
		}
		if !hasMenuLayout && strings.HasPrefix(path, menuGeometryPath) {
			continue
		}
		if !hasPopover && strings.HasPrefix(path, popoverGeometryPath) {
			continue
		}
		if !hasSegments && strings.HasPrefix(path, segmentGeometryPath) {
			continue
		}
		var entry TokenEntry
		switch v := field.Interface().(type) {
		case Color:
			if v == (Color{}) {
				continue
			}
			entry = TokenEntry{"color", colorValue(v)}
		case Shadow:
			if v == (Shadow{}) {
				continue
			}
			entry = TokenEntry{"shadow", map[string]any{
				"color": colorValue(v.Color), "offsetX": pixels(v.X), "offsetY": pixels(v.Y),
				"blur": pixels(v.Blur), "spread": pixels(v.Spread),
			}}
		case time.Duration:
			// A millisecond has six decimal places of nanosecond precision.
			n := big.NewRat(int64(v), int64(time.Millisecond)).FloatString(6)
			entry = TokenEntry{"duration", quantity{json.Number(strings.TrimSuffix(strings.TrimRight(n, "0"), ".")), "ms"}}
		case string:
			if v == "" {
				continue
			}
			entry = TokenEntry{"string", v}
		case Number:
			entry = TokenEntry{"number", v}
		case float32:
			entry = TokenEntry{"dimension", pixels(v)}
		default:
			panic("unsupported theme field: " + path)
		}
		set.Tokens[path] = entry
	}
	return Document{Sets: []Set{set}, Themes: []ThemeBinding{{
		ID: t.ID, Name: t.Name, Group: t.Group, Mode: t.Mode, Style: t.Style, Sets: []string{set.Name},
	}}}
}

// DocumentToTheme resolves a binding into an independent theme. A partial
// code-block layout overrides Craft metrics, including explicitly zero insets.
// Other absent fields keep their zero value. Extra tokens can supply aliases.
func DocumentToTheme(d Document, id string) (*Theme, error) {
	binding, err := d.binding(id)
	if err != nil {
		return nil, err
	}
	entries, err := d.resolve(binding)
	if err != nil {
		return nil, err
	}
	return themeFromEntries(binding, entries)
}

func themeFromEntries(b ThemeBinding, entries TokenSet) (*Theme, error) {
	t := &Theme{ID: b.ID, Name: b.Name, Group: b.Group, Mode: b.Mode, Style: b.Style}
	hasCodeLayout := false
	for path, field := range themeFields(t) {
		entry, ok := entries[path]
		if !ok {
			continue
		}
		if !hasCodeLayout && strings.HasPrefix(path, codeBlockGeometryPath) {
			t.Geo.CodeBlock = t.Geo.ResolvedCodeBlock()
			hasCodeLayout = true
		}
		var kind string
		var value any
		var err error
		switch field.Interface().(type) {
		case Color:
			kind = "color"
			value, err = readColor(entry.Value)
		case Shadow:
			kind = "shadow"
			value, err = readShadow(entry.Value)
		case time.Duration:
			kind = "duration"
			value, err = readDuration(entry.Value)
		case string:
			kind = "string"
			var ok bool
			if value, ok = entry.Value.(string); !ok {
				err = fmt.Errorf("expected a string, got %v", entry.Value)
			}
		case Number:
			kind = "number"
			var n float64
			n, err = readNumber(entry.Value, 64)
			value = Number(n)
		case float32:
			kind = "dimension"
			value, err = readPixels(entry.Value)
		}
		if entry.Type != kind {
			err = fmt.Errorf("expected type %q, got %q", kind, entry.Type)
		}
		if err != nil {
			return nil, fmt.Errorf("theme %q token %q: %w", b.ID, path, err)
		}
		field.Set(reflect.ValueOf(value))
	}
	return t, nil
}

// A single traversal keeps both directions aligned, including fixed-size arrays.
func themeFields(t *Theme) iter.Seq2[string, reflect.Value] {
	return func(yield func(string, reflect.Value) bool) {
		var walk func(string, reflect.Value) bool
		walk = func(path string, v reflect.Value) bool {
			switch {
			case v.Type() == reflect.TypeFor[Color](), v.Type() == reflect.TypeFor[Shadow]():
				return yield(path, v)
			case v.Kind() == reflect.Struct:
				for f, child := range v.Fields() {
					if path == "" && child.Kind() == reflect.String { // Identity belongs to the binding.
						continue
					}
					name := lowerCamel(f.Name)
					if path != "" {
						name = path + "." + name
					}
					if !walk(name, child) {
						return false
					}
				}
			case v.Kind() == reflect.Array:
				for i := range v.Len() {
					if !walk(path+"."+strconv.Itoa(i), v.Index(i)) {
						return false
					}
				}
			default:
				return yield(path, v)
			}
			return true
		}
		walk("", reflect.ValueOf(t).Elem())
	}
}

func lowerCamel(name string) string {
	i := 1
	for i < len(name) && name[i] >= 'A' && name[i] <= 'Z' && (i+1 == len(name) || name[i+1] < 'a' || name[i+1] > 'z') {
		i++
	}
	return strings.ToLower(name[:i]) + name[i:]
}

func colorValue(c Color) map[string]any {
	return map[string]any{"colorSpace": c.Space, "components": [3]float32{c.C1, c.C2, c.C3}, "alpha": c.A}
}

func readColor(value any) (Color, error) {
	obj, _ := value.(map[string]any)
	space, _ := obj["colorSpace"].(string)
	components, _ := obj["components"].([]any)
	if (space != "srgb" && space != "oklch") || len(components) != 3 {
		return Color{}, fmt.Errorf("expected three srgb or oklch color components, got %v", value)
	}
	c := Color{Space: space, A: 1}
	for i, dest := range []*float32{&c.C1, &c.C2, &c.C3} {
		n, err := floatValue(components[i])
		if err != nil {
			return Color{}, err
		}
		*dest = n
	}
	if alpha, exists := obj["alpha"]; exists {
		a, err := floatValue(alpha)
		if err != nil || a < 0 || a > 1 {
			return Color{}, fmt.Errorf("invalid color alpha %v", alpha)
		}
		c.A = a
	}
	return c, nil
}

func floatValue(v any) (float32, error) {
	n, err := readNumber(v, 32)
	return float32(n), err
}

func readNumber(v any, bits int) (float64, error) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, fmt.Errorf("expected a number, got %v", v)
	}
	return strconv.ParseFloat(n.String(), bits)
}

type quantity struct {
	Value json.Number `json:"value"`
	Unit  string      `json:"unit"`
}

func pixels(n float32) quantity {
	return quantity{json.Number(strconv.FormatFloat(float64(n), 'g', -1, 32)), "px"}
}

func readQuantity(value any, units ...string) (quantity, error) {
	obj, _ := value.(map[string]any)
	n, ok := obj["value"].(json.Number)
	unit, _ := obj["unit"].(string)
	if !ok || !slices.Contains(units, unit) {
		return quantity{}, fmt.Errorf("expected a number with unit %s, got %v", strings.Join(units, " or "), value)
	}
	return quantity{n, unit}, nil
}

func readPixels(value any) (float32, error) {
	q, err := readQuantity(value, "px")
	if err != nil {
		return 0, err
	}
	return floatValue(q.Value)
}

func readDuration(value any) (time.Duration, error) {
	q, err := readQuantity(value, "ms", "s")
	if err != nil {
		return 0, err
	}
	unit := time.Millisecond
	if q.Unit == "s" {
		unit = time.Second
	}
	r, ok := new(big.Rat).SetString(q.Value.String())
	if ok {
		r.Mul(r, big.NewRat(int64(unit), 1))
		if r.IsInt() && r.Num().IsInt64() {
			return time.Duration(r.Num().Int64()), nil
		}
	}
	return 0, fmt.Errorf("duration %s%s cannot be represented in nanoseconds", q.Value, q.Unit)
}

func readShadow(value any) (Shadow, error) {
	obj, _ := value.(map[string]any)
	color, err := readColor(obj["color"])
	if err != nil {
		return Shadow{}, err
	}
	s := Shadow{Color: color}
	for _, part := range []struct {
		key string
		dst *float32
	}{{"offsetX", &s.X}, {"offsetY", &s.Y}, {"blur", &s.Blur}, {"spread", &s.Spread}} {
		*part.dst, err = readPixels(obj[part.key])
		if err != nil {
			return Shadow{}, fmt.Errorf("%s: %w", part.key, err)
		}
	}
	return s, nil
}
