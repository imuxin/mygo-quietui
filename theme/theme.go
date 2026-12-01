// Package theme connects Quiet's read-only design tokens to MyGo windows and subtrees.
package theme

import (
	"runtime"
	"sync"
	"weak"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

// Current returns the original tokens of the nearest Quiet scope. A native
// MyGo theme follows its Dark flag. A missing context selects Quiet light.
func Current(c *mygo.Context) *token.Theme {
	if native := c.Theme(); native != nil {
		if t := source(native); t != nil {
			return t
		}
		if native.Dark {
			return preset.Dark()
		}
	}
	return preset.Light()
}

// Apply sets the window's theme for the current frame. A nil theme selects
// Quiet light. MyGo keeps any active subtree's local theme until it exits.
func Apply(c *mygo.Context, t *token.Theme) {
	if c.Valid() {
		c.SetTheme(Project(t))
	}
}

// Scoped returns a themed column. Its Children callback, descendant native
// widgets, and overlays opened there share t. A nil theme inherits the scope.
func Scoped(c *mygo.Context, t *token.Theme) mygo.Element {
	if !c.Valid() {
		return mygo.Element{}
	}
	if t == nil {
		return mygo.Themed(c, nil)
	}
	return mygo.Themed(c, Project(t))
}

// Color projects a straight-alpha token. OKLCH retains MyGo's native wide
// color for displays that support it, including a mapped sRGB fallback.
func Color(c token.Color) mygo.Color {
	if c.Space == token.SpaceOKLCH {
		return mygo.Oklch(c.C1, c.C2, c.C3).Alpha(c.A)
	}
	r, g, b, a := c.ToSRGB()
	return mygo.Color{R: r, G: g, B: b, A: a}
}

// Pointing at native keeps the entire allocation live, including its source.
// The source has no back-pointer. Both cache indices and the cleanup argument
// contain only weak references, so unmounting a custom theme can collect both.
type projection struct {
	native mygo.Theme
	source *token.Theme
}

type projectionKey struct {
	tokens weak.Pointer[token.Theme]
	native weak.Pointer[mygo.Theme]
}

var projections = struct {
	sync.RWMutex
	forward map[weak.Pointer[token.Theme]]weak.Pointer[mygo.Theme]
	reverse map[weak.Pointer[mygo.Theme]]weak.Pointer[token.Theme]
}{forward: make(map[weak.Pointer[token.Theme]]weak.Pointer[mygo.Theme]), reverse: make(map[weak.Pointer[mygo.Theme]]weak.Pointer[token.Theme])}

// Project returns a shared read-only native theme, stable for as long as the
// projection is reachable. Clone the tokens before projecting changed values.
func Project(t *token.Theme) *mygo.Theme {
	if t == nil {
		t = preset.Light()
	}
	key := weak.Make(t)
	projections.RLock()
	native := projections.forward[key].Value()
	projections.RUnlock()
	if native != nil {
		return native
	}

	projections.Lock()
	defer projections.Unlock()
	if native = projections.forward[key].Value(); native != nil {
		return native
	}
	p := &projection{native: nativeTheme(t), source: t}
	ref := weak.Make(&p.native)
	projections.forward[key], projections.reverse[ref] = ref, key
	runtime.AddCleanup(p, forget, projectionKey{tokens: key, native: ref})
	return &p.native
}

func source(native *mygo.Theme) *token.Theme {
	key := weak.Make(native)
	projections.RLock()
	t := projections.reverse[key].Value()
	projections.RUnlock()
	runtime.KeepAlive(native)
	return t
}

func forget(key projectionKey) {
	projections.Lock()
	defer projections.Unlock()
	// A collected projection may have been replaced before its cleanup ran.
	if projections.forward[key.tokens] == key.native {
		delete(projections.forward, key.tokens)
	}
	delete(projections.reverse, key.native)
}

func nativeTheme(t *token.Theme) mygo.Theme {
	c := &t.Colors
	native := mygo.LightTheme()
	if t.Mode == token.Dark {
		native = mygo.DarkTheme()
	}
	native.Background = Color(c.Background)
	native.Surface, native.SurfaceHover, native.SurfacePressed = Color(c.Control), Color(c.ControlHover), Color(c.ControlPressed)
	native.Text, native.TextMuted, native.Border = Color(c.Foreground), Color(c.MutedForeground), Color(c.Border)
	native.Accent, native.AccentText = Color(c.Primary), Color(c.PrimaryForeground)
	native.AccentHover, native.AccentPressed = Color(c.PrimaryHover), Color(c.PrimaryHover)
	native.Danger, native.Success, native.Warning = Color(c.Destructive), Color(c.Success), Color(c.Warning)
	native.Selection = Color(c.Selection)
	native.Focus, native.FocusRingWidth, native.FocusRingOffset = Color(c.Ring.Alpha(0.5)), 3, 0
	native.Inverse, native.InverseText = Color(c.Primary), Color(c.PrimaryForeground)
	native.TooltipDelay = t.Motion.TooltipDelay
	if native.TooltipDelay == 0 {
		native.TooltipDelay = -1 // MyGo reserves zero for its 600 ms default.
	}
	native.Radius, native.FontSize, native.Spacing = t.Geo.ControlRadius, t.Geo.Body, t.Geo.Spacing
	return *native
}
