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

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Name identifies a glyph. String literals such as "folder-open" can be used directly.
type Name string

// Glyph draws a square icon in logical pixels, filling its currentColor with
// color. The kind-* marks of the creation menu keep their own colors. Unknown
// names reserve the same space and draw nothing. Nonpositive or nonfinite sizes reserve zero space.
// A glyph is decorative by default. Use Element.Label when it stands alone,
// or label its enclosing button when it identifies an action.
func Glyph(name Name, size float32, color s.Color) mygo.Element {
	if !(size > 0 && size <= math.MaxFloat32) {
		size = 0
	}
	if strings.HasPrefix(string(name), kindPrefix) {
		return mygo.Image(glyphs[name]).Style(s.Width(size), s.Height(size), s.TextColor(color))
	}
	return mygo.Icon(glyphs[name]).Style(s.Width(size), s.Height(size), s.TextColor(color))
}

// kindPrefix names the full-color marks in art/quiet-kinds.
const kindPrefix = "kind-"

// Names returns every accepted name in lexical order, including explicit aliases.
// Callers may modify the returned slice.
func Names() []Name { return slices.Sorted(maps.Keys(glyphs)) }

// Keep the upstream notices with the drawings in binaries that import icon.
//
//go:embed art/*/*.svg licenses/*.txt
var assets embed.FS

var glyphs = loadGlyphs()

func loadGlyphs() map[Name]*mygo.SVG {
	icons := originalGlyphs()
	register := func(name Name, vector *mygo.SVG) {
		if _, taken := icons[name]; taken || vector == nil {
			panic(fmt.Sprintf("icon: invalid or duplicate glyph %q", name))
		}
		icons[name] = vector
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
			data, err := assets.ReadFile(path)
			if err != nil {
				panic(err)
			}
			vector, err := mygo.ParseSVG(data)
			if err != nil {
				panic(fmt.Sprintf("icon: %s: %v", path, err))
			}
			register(Name(name), vector)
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
