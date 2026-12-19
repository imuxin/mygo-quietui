// Package theme connects Quiet's read-only design tokens to MyGo windows and subtrees.
package theme

import (
	"runtime"
	"sync"
	"weak"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

// Current returns the original tokens of the nearest Quiet scope. A native
// MyGo theme follows its Dark flag.
func Current() *token.Theme {
	return fromNative(mygo.Current().Theme())
}

// Bound captures the theme lookup at element construction time. Inside a
// theme.ScopedFunc or theme.WithScope subtree (including descendants mounted
// later inside Show, For, DynamicOn, DialogBase, PopoverBase, or MenuBase) it
// returns the dynamic scope lookup; inside a static theme.Scoped subtree it
// pins that scoped theme so later reactive style and material re-evaluations
// (hover, press, focus) keep the scoped theme rather than falling back to the
// window theme. Outside a scoped subtree it returns Current so window theme
// switches propagate reactively.
func Bound() func() *token.Theme {
	c := mygo.Current()
	native := mygo.Untrack(c.Theme)
	if sc, ok := activeScope(c); ok && (sc.native == nil || native == sc.native) {
		return sc.fn
	}
	if entry, ok := lookupScoped(native); ok {
		if entry.fn != nil {
			return entry.fn
		}
		tok := entry.source
		return func() *token.Theme { return tok }
	}
	tok := fromNative(native)
	hasApplied, matches := isWindowTheme(c, native)
	if (hasApplied && !matches) || (!hasApplied && source(native) != nil) {
		return func() *token.Theme { return tok }
	}
	return func() *token.Theme { return fromNative(c.Theme()) }
}

func fromNative(native *mygo.Theme) *token.Theme {
	if native != nil {
		if entry, ok := lookupScoped(native); ok && entry.source != nil {
			return entry.source
		}
		if t := source(native); t != nil {
			return t
		}
		if native.Dark {
			return preset.Dark()
		}
	}
	return preset.Light()
}

type scopedProjection struct {
	native mygo.Theme
	source *token.Theme
}

type scopedEntry struct {
	source *token.Theme
	fn     func() *token.Theme
}

var scopedProjections = struct {
	sync.RWMutex
	entries map[weak.Pointer[mygo.Theme]]scopedEntry
}{entries: make(map[weak.Pointer[mygo.Theme]]scopedEntry)}

func newScopedProjection(t *token.Theme, fn func() *token.Theme) *mygo.Theme {
	if t == nil {
		t = preset.Light()
	}
	sp := &scopedProjection{native: *Project(t), source: t}
	ref := weak.Make(&sp.native)
	scopedProjections.Lock()
	scopedProjections.entries[ref] = scopedEntry{source: t, fn: fn}
	scopedProjections.Unlock()
	runtime.AddCleanup(sp, forgetScoped, ref)
	return &sp.native
}

func lookupScoped(native *mygo.Theme) (scopedEntry, bool) {
	if native == nil {
		return scopedEntry{}, false
	}
	key := weak.Make(native)
	scopedProjections.RLock()
	entry, ok := scopedProjections.entries[key]
	scopedProjections.RUnlock()
	runtime.KeepAlive(native)
	return entry, ok
}

func forgetScoped(ref weak.Pointer[mygo.Theme]) {
	scopedProjections.Lock()
	delete(scopedProjections.entries, ref)
	scopedProjections.Unlock()
}

type scopeEntry struct {
	fn     func() *token.Theme
	native *mygo.Theme
}

var (
	appliedMu sync.RWMutex
	applied   = make(map[weak.Pointer[mygo.Context]][]weak.Pointer[mygo.Theme])

	scopesMu sync.Mutex
	scopes   = make(map[*mygo.Context][]scopeEntry)
)

func activeScope(c *mygo.Context) (scopeEntry, bool) {
	if c == nil {
		return scopeEntry{}, false
	}
	scopesMu.Lock()
	defer scopesMu.Unlock()
	stack := scopes[c]
	if len(stack) == 0 {
		return scopeEntry{}, false
	}
	return stack[len(stack)-1], true
}

func recordWindowThemes(c *mygo.Context, natives ...*mygo.Theme) {
	key := weak.Make(c)
	refs := make([]weak.Pointer[mygo.Theme], 0, len(natives))
	for _, n := range natives {
		if n != nil {
			refs = append(refs, weak.Make(n))
		}
	}
	appliedMu.Lock()
	_, existed := applied[key]
	if len(refs) == 0 {
		delete(applied, key)
	} else {
		applied[key] = refs
	}
	appliedMu.Unlock()
	if !existed && len(refs) > 0 {
		runtime.AddCleanup(c, func(k weak.Pointer[mygo.Context]) {
			appliedMu.Lock()
			delete(applied, k)
			appliedMu.Unlock()
		}, key)
	}
}

func isWindowTheme(c *mygo.Context, native *mygo.Theme) (hasApplied, matches bool) {
	appliedMu.RLock()
	refs := applied[weak.Make(c)]
	appliedMu.RUnlock()
	if len(refs) == 0 {
		return false, false
	}
	for _, ref := range refs {
		if ref.Value() == native {
			return true, true
		}
	}
	return true, false
}

// Apply sets the window's theme. A nil theme selects Quiet light.
// System HighContrast and TextScale preferences are reflected reactively.
func Apply(t *token.Theme) {
	c := mygo.Current()
	applyOne := func(prefs mygo.Preferences) {
		adapted := WithPreferences(t, prefs)
		native := Project(adapted)
		recordWindowThemes(c, native)
		c.SetTheme(native)
	}
	mygo.Watch(func() mygo.Preferences {
		p := c.Preferences()
		return mygo.Preferences{HighContrast: p.HighContrast, TextScale: p.TextScale}
	}, func(prefs, _ mygo.Preferences) {
		applyOne(prefs)
	})
}

// ApplyThemes has the window follow the system's appearance using light and
// dark. Passing nil for either reverts to MyGo's default light and dark themes.
// System HighContrast and TextScale preferences are reflected reactively.
func ApplyThemes(light, dark *token.Theme) {
	c := mygo.Current()
	if light == nil || dark == nil {
		recordWindowThemes(c)
		c.SetThemes(nil, nil)
		return
	}
	mygo.Watch(func() mygo.Preferences {
		p := c.Preferences()
		return mygo.Preferences{HighContrast: p.HighContrast, TextScale: p.TextScale}
	}, func(prefs, _ mygo.Preferences) {
		ln, dn := Project(WithPreferences(light, prefs)), Project(WithPreferences(dark, prefs))
		recordWindowThemes(c, ln, dn)
		c.SetThemes(ln, dn)
	})
}

// Scoped returns a themed column. Its Children callback, descendant native
// widgets, and overlays opened there share t. A nil theme inherits the scope.
func Scoped(t *token.Theme) mygo.Element {
	if t == nil {
		return mygo.Themed((*mygo.Theme)(nil))
	}
	return mygo.Themed(newScopedProjection(t, nil))
}

// ScopedFunc returns a themed column whose theme reactively follows fn without
// remounting its children. Descendants that capture theme.Bound() during
// children or in deferred subtrees/overlays follow fn reactively as well.
func ScopedFunc(fn func() *token.Theme, children func()) mygo.Element {
	var (
		lastTok    *token.Theme
		lastNative *mygo.Theme
	)
	el := mygo.Themed(func() *mygo.Theme {
		if fn == nil {
			return nil
		}
		t := fn()
		if t == nil {
			lastTok, lastNative = nil, nil
			return nil
		}
		if t == lastTok && lastNative != nil {
			return lastNative
		}
		lastTok = t
		lastNative = newScopedProjection(t, fn)
		return lastNative
	})
	if children != nil {
		el.Children(func() {
			WithScope(fn, children)
		})
	}
	return el
}

// WithScope binds fn as the active reactive theme lookup for theme.Bound()
// during children. Descendants inside a ScopedFunc inherit fn automatically
// through the retained tree; WithScope remains useful when fn temporarily
// returns nil or outside a ScopedFunc element.
func WithScope(fn func() *token.Theme, children func()) {
	if children == nil {
		return
	}
	c := mygo.Current()
	if c == nil || fn == nil {
		children()
		return
	}
	native := mygo.Untrack(c.Theme)
	if _, ok := lookupScoped(native); !ok {
		if tok := mygo.Untrack(fn); tok != nil {
			native = Project(tok)
		}
	}
	scopesMu.Lock()
	scopes[c] = append(scopes[c], scopeEntry{fn: fn, native: native})
	scopesMu.Unlock()
	defer func() {
		scopesMu.Lock()
		stack := scopes[c]
		if len(stack) <= 1 {
			delete(scopes, c)
		} else {
			scopes[c] = stack[:len(stack)-1]
		}
		scopesMu.Unlock()
	}()
	children()
}

// WithPreferences adapts t to desktop accessibility preferences (HighContrast
// and TextScale). When prefs leaves both at their default values, t is returned
// unchanged without cloning.
func WithPreferences(t *token.Theme, prefs mygo.Preferences) *token.Theme {
	if t == nil {
		t = preset.Light()
	}
	scale := prefs.TextScale
	hasScale := scale > 0 && scale != 1
	if !prefs.HighContrast && !hasScale {
		return t
	}
	out := t.Clone()
	if hasScale {
		out.Geo.Body *= scale
		out.Geo.Caption *= scale
		if out.Geo.Menu.FontSize > 0 {
			out.Geo.Menu.FontSize *= scale
		}
		if out.Geo.Menu.ShortcutSize > 0 {
			out.Geo.Menu.ShortcutSize *= scale
		}
		if out.Geo.CodeBlock.FontSize > 0 {
			out.Geo.CodeBlock.FontSize *= scale
			out.Geo.CodeBlock.LineHeight *= scale
			out.Geo.CodeBlock.NumberSize *= scale
		}
	}
	if prefs.HighContrast {
		fg := out.Colors.Foreground
		out.Colors.Border = out.Colors.Border.MixOklab(fg, 0.45)
		out.Colors.Input = out.Colors.Input.MixOklab(fg, 0.45)
		out.Colors.OutlineBorder = out.Colors.OutlineBorder.MixOklab(fg, 0.45)
		out.Colors.MutedForeground = out.Colors.MutedForeground.MixOklab(fg, 0.4)
		out.Colors.Ring = out.Colors.Ring.WithAlpha(1)
		out.Colors.ScrollThumb = out.Colors.ScrollThumb.MixOklab(fg, 0.35)
	}
	return out
}

// Color projects a straight-alpha token. OKLCH retains MyGo's native wide
// color for displays that support it, including a mapped sRGB fallback.
func Color(c token.Color) s.Color {
	if c.Space == token.SpaceOKLCH {
		return s.Oklch(c.C1, c.C2, c.C3).Alpha(c.A)
	}
	r, g, b, a := c.ToSRGB()
	return s.RGBA(r, g, b, float32(a)/255)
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

var forgetHook func()

func forget(key projectionKey) {
	projections.Lock()
	// A collected projection may have been replaced before its cleanup ran.
	if projections.forward[key.tokens] == key.native {
		delete(projections.forward, key.tokens)
	}
	delete(projections.reverse, key.native)
	hook := forgetHook
	projections.Unlock()
	if hook != nil {
		hook()
	}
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
	native.BorderStrong, native.Scrollbar = Color(c.Input), Color(c.ScrollThumb)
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
