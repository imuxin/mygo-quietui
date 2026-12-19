// Package icon draws the interface icons ported from Quiet with MyGo's native
// vector renderer.
// Quiet's shell and editor filenames are available without the .svg extension.
// Board icons use the prefix "excalidraw/". PROVENANCE.md records the artwork
// and licenses behind these names.
package icon

import (
	"embed"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Name identifies a glyph. String literals such as "folder-open" can be used directly.
type Name string

// SVG returns the parsed vector drawing for name, or nil if name is unknown.
// Each drawing is parsed at most once on first access, and aliases share their
// target's *mygo.SVG pointer.
func SVG(name Name) *mygo.SVG {
	load := catalog()[name]
	if load == nil {
		return nil
	}
	return load()
}

// Glyph draws a square icon in logical pixels, filling its currentColor with
// color when color.IsSet() is true. Passing the zero s.Color{} leaves TextColor
// unset so the glyph inherits its parent element's TextColor with zero extra
// bindings. The kind-* marks of the creation menu keep their own colors.
// Unknown names reserve the same space and draw nothing. Nonpositive or
// nonfinite sizes reserve zero space.
// A glyph is decorative by default. Use Element.Label when it stands alone,
// or label its enclosing button when it identifies an action.
func Glyph(name Name, size float32, color s.Color) mygo.Element {
	if !(size > 0 && size <= math.MaxFloat32) {
		size = 0
	}
	vec := SVG(name)
	var el mygo.Element
	if strings.HasPrefix(string(name), kindPrefix) {
		el = mygo.Image(vec).Element
	} else {
		el = mygo.Icon(vec)
	}
	if color.IsSet() {
		return el.Style(s.Width(size), s.Height(size), s.TextColor(color))
	}
	return el.Style(s.Width(size), s.Height(size))
}

// kindPrefix names the full-color marks in art/quiet-kinds.
const kindPrefix = "kind-"

// Names returns every accepted name in lexical order, including explicit aliases.
// Callers may modify the returned slice.
func Names() []Name { return slices.Clone(sortedNames()) }

// Keep the upstream notices with the drawings in binaries that import icon.
//
//go:embed art/*/*.svg licenses/*.txt
var assets embed.FS

var (
	catalog     = sync.OnceValue(loadCatalog)
	sortedNames = sync.OnceValue(func() []Name { return slices.Sorted(maps.Keys(catalog())) })
)

func loadCatalog() map[Name]func() *mygo.SVG {
	icons := make(map[Name]func() *mygo.SVG, 340)
	register := func(name Name, loader func() *mygo.SVG) {
		if _, taken := icons[name]; taken || loader == nil {
			panic(fmt.Sprintf("icon: invalid or duplicate glyph %q", name))
		}
		icons[name] = loader
	}
	for name, raw := range originalGlyphs() {
		register(name, sync.OnceValue(func() *mygo.SVG {
			return mygo.MustParseSVG([]byte(raw))
		}))
	}
	for _, source := range []string{"quiet-shell", "quiet-editor", "quiet-kinds", "lucide", "excalidraw"} {
		paths, err := fs.Glob(assets, "art/"+source+"/*.svg")
		if err != nil || len(paths) == 0 {
			panic(fmt.Sprintf("icon: missing embedded drawings in %s: %v", source, err))
		}
		for _, path := range paths {
			name := strings.TrimSuffix(strings.TrimPrefix(path, "art/"+source+"/"), ".svg")
			if source == "excalidraw" {
				name = source + "/" + name
			}
			register(Name(name), sync.OnceValue(func() *mygo.SVG {
				data, err := assets.ReadFile(path)
				if err != nil {
					panic(err)
				}
				vector, err := mygo.ParseSVG(data)
				if err != nil {
					panic(fmt.Sprintf("icon: %s: %v", path, err))
				}
				return vector
			}))
		}
	}
	for alias, target := range aliases() {
		register(alias, icons[target])
	}
	return icons
}

// Alias targets are always drawings, so names resolve in one lookup and an
// unknown name can never acquire another icon's artwork by default.
func aliases() map[Name]Name {
	return map[Name]Name{
		"arrow-redo": "redo", "arrow-undo": "undo", "circle-question": "circle-help",
		"close": "x", "document": "doc", "expand": "maximize", "file-text": "doc",
		"fit-page": "maximize", "grid": "view-grid", "grip": "grip-vertical",
		"indent-align": "align-left", "list": "view-list", "more": "ellipsis", "pause": "pause-filled",
		"play": "play-filled", "settings": "settings-gear",

		"excalidraw/arrow": "arrow-right", "excalidraw/bring-to-front": "layer-front",
		"excalidraw/close": "x", "excalidraw/collapse-down": "chevron-down",
		"excalidraw/collapse-up": "chevron-up", "excalidraw/crop": "crop",
		"excalidraw/diamond": "diamond", "excalidraw/duplicate": "copy",
		"excalidraw/ellipse": "shape-circle", "excalidraw/eraser": "eraser",
		"excalidraw/frame": "frame", "excalidraw/hamburger": "menu",
		"excalidraw/hand": "hand", "excalidraw/help": "circle-help",
		"excalidraw/image": "image", "excalidraw/lasso": "lasso",
		"excalidraw/line": "shape-line", "excalidraw/locked": "lock",
		"excalidraw/rectangle": "shape-square", "excalidraw/redo": "redo",
		"excalidraw/search": "search", "excalidraw/selection": "pointer",
		"excalidraw/sticky-note": "sticky-note", "excalidraw/text": "type",
		"excalidraw/text-align-bottom": "valign-bottom", "excalidraw/text-align-center": "align-center",
		"excalidraw/text-align-left": "align-left", "excalidraw/text-align-middle": "valign-middle",
		"excalidraw/text-align-right": "align-right", "excalidraw/text-align-top": "valign-top",
		"excalidraw/trash": "trash-2", "excalidraw/undo": "undo",
		"excalidraw/unlocked": "lock-open", "excalidraw/zoom-in": "zoom-in",
		"excalidraw/zoom-out": "zoom-out",
	}
}
