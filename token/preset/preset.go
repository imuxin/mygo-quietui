// Package preset supplies Quiet's shared, read-only themes. Clone a preset
// before editing it, then publish the clone as read-only when applying it.
package preset

import (
	"runtime"
	"time"

	"github.com/imuxin/mygo-quietui/token"
)

var (
	light = quiet(token.Light)
	dark  = quiet(token.Dark)
)

// Light returns the Quiet light appearance.
func Light() *token.Theme { return light }

// Dark returns the Quiet dark appearance.
func Dark() *token.Theme { return dark }

// WithFeishuCodeBlocks returns an independent copy of base with the code-block
// style of a fresh Quiet library. A nil base selects Quiet light. Reuse the
// result when applying the same theme across frames.
func WithFeishuCodeBlocks(base *token.Theme) *token.Theme {
	if base == nil {
		base = Light()
	}
	t := base.Clone()
	switch runtime.GOOS {
	case "darwin", "ios":
		t.Fonts.CodeBlock = "Menlo"
	case "windows":
		t.Fonts.CodeBlock = "Consolas"
	case "js", "wasip1":
		t.Fonts.CodeBlock = "JetBrains Mono"
	default:
		t.Fonts.CodeBlock = "Noto Sans Mono"
	}
	t.Geo.CodeBlock = token.CodeBlockGeometry{
		Radius: 8, HeaderInset: 8, CaptionStart: 28, CaptionHeight: 30, FoldStart: 3, FoldedHeight: 38,
		BodyTop: 40, BodyEnd: 20, BodyBottom: 26, NumberWidth: 35, NumberInset: 0, ColumnGap: 24,
		FontSize: 14, LineHeight: 22, NumberSize: 14, ToolIcon: 16, WrapDivider: -9,
	}
	// code_block_feishu uses the UD overlay and text colors directly. Its
	// line-number column shares the body surface right up to the source text.
	pick := paletteColor(t.Mode)
	b := &t.Colors.CodeBlock
	b.Body = pick(0xf5f6f7, 0x222324)
	clear := token.RGBA(0, 0, 0, 0)
	b.Gutter, b.GutterLine = clear, clear
	b.Border, b.HoverBorder = pick(0xdee0e3, 0x303234), pick(0x336df4, 0x3f7bff)
	b.Text, b.Language = pick(0x2b2f36, 0xccd2db), pick(0x1f2329, 0xdbe0e9)
	b.LineNumber = pick(0x646a73, 0x8d949d)
	b.ToolText, b.Icon = b.LineNumber, pick(0x191919, 0xccd2db)
	b.Divider, b.Hover = b.Language.WithAlpha(.15), b.Language.WithAlpha(.10)
	b.FoldHover, b.Pressed = b.Language.WithAlpha(.08), b.Language.WithAlpha(.20)
	b.Caret, b.Selection = b.Language, pick(0x1456f0, 0x3277ff).WithAlpha(.18)
	return t
}

// All returns the light and dark appearances in gallery order.
func All() []*token.Theme { return []*token.Theme{light, dark} }

// NewRegistry returns a registry containing both Quiet presets.
func NewRegistry() *token.Registry {
	r := token.NewRegistry()
	r.MustRegister(light)
	r.MustRegister(dark)
	return r
}

func quiet(mode token.Mode) *token.Theme {
	const radius = 12
	t := &token.Theme{
		ID: "quiet-light", Name: "Quiet Light", Group: "quiet", Mode: mode, Style: token.Clean,
		Geo: token.Geometry{
			Radius: radius, ControlRadius: radius - 2, RowRadius: radius - 4, CardRadius: radius + 4, ToastRadius: radius + 8,
			ControlHeight: 36, SmallHeight: 32, LargeHeight: 40, ToolHeight: 28, XSHeight: 24, MenuRow: 32, MenuPadding: 4,
			Body: 14, Caption: 12, Spacing: 4, TableHeader: 40, TableRow: 36, CellPadding: 8,
			SwitchWidth: 32, SwitchHeight: 18.4, SwitchThumb: 16,
		},
		Opacity: token.Opacity{SwitchTrackOff: 1, InvalidEdge: 1, InvalidHalo: .2},
		Motion: token.Motion{
			Fast: 150 * time.Millisecond, Normal: 220 * time.Millisecond, Slow: 320 * time.Millisecond,
			Standard: [4]token.Number{.22, 1, .36, 1}, Emphasized: [4]token.Number{.34, 1.56, .64, 1},
			Switch: 150 * time.Millisecond, Hover: 150 * time.Millisecond, Menu: 300 * time.Millisecond,
			ScrollHold: 600 * time.Millisecond, ScrollFade: 150 * time.Millisecond, ToastFade: 300 * time.Millisecond,
		},
		Shadows: elevations(mode),
	}
	if mode == token.Dark {
		t.ID, t.Name = "quiet-dark", "Quiet Dark"
		t.Geo.SegmentBorderWidth = 1
		t.Opacity = token.Opacity{SwitchTrackOff: .8, InvalidEdge: .5, InvalidHalo: .4}
		t.BoardFilter = token.SceneFilter{Invert: .93, HueRotateDegrees: 180}
	}
	t.Geo.CodeBlock = t.Geo.ResolvedCodeBlock()
	t.Colors = colors(mode)
	return t
}

func rgb(v uint32) token.Color { return token.RGB(uint8(v>>16), uint8(v>>8), uint8(v)) }

func paletteColor(mode token.Mode) func(light, dark uint32) token.Color {
	return func(light, dark uint32) token.Color {
		if mode == token.Dark {
			return rgb(dark)
		}
		return rgb(light)
	}
}

// The UI ramp is Quiet's design::color. Document and material roles use the
// Craft palette in theme.rs and the raised paper and lit edge in folder_card.rs.
func colors(mode token.Mode) token.Colors {
	pick := paletteColor(mode)
	white, black := rgb(0xffffff), rgb(0)
	c := token.Colors{
		Background: pick(0xffffff, 0x1c1c1c), Sidebar: pick(0xeff0f1, 0x262727),
		Card: pick(0xffffff, 0x262626), Foreground: pick(0x0a0a0a, 0xfafafa), MutedForeground: pick(0x737373, 0xa1a1a1),
		Primary: pick(0x171717, 0xe5e5e5), PrimaryForeground: pick(0xfafafa, 0x171717),
		Secondary: pick(0xf5f5f5, 0x262626), Accent: pick(0xf5f5f5, 0x404040), AccentForeground: pick(0x171717, 0xfafafa),
		Border: rgb(0xe5e5e5), Input: rgb(0xe5e5e5), Ring: pick(0xa1a1a1, 0x737373),
		Control: white, ControlHover: white, ControlPressed: pick(0, 0xffffff).WithAlpha(0.09),
		Destructive: pick(0xe7000b, 0xff6467), Overlay: black.WithAlpha(0.10),
		Link: pick(0x105592, 0x4f8ecf), Success: rgb(0x00c950), Warning: rgb(0xfe9a00),
		Selection: rgb(0x3a85f7).WithAlpha(0.24), Code: pick(0xfbfbfb, 0x1f1f1f),
		Callout: pick(0xfff7ed, 0x262019), PaperInk: pick(0x1f2225, 0xdee2e6),
		Paper: pick(0xffffff, 0x2c2c2e), GlassHighlight: white.WithAlpha(0.85),
	}
	c.Popover, c.Muted, c.RaisedHover = c.Card, c.Secondary, c.Accent
	c.PrimaryHover = c.Primary.Alpha(0.80)
	// Secondary and foreground are neutral, so the HSL lightness mix is a
	// single gamma-encoded sRGB channel. Keep the fraction until projection.
	hover := c.Secondary.C1*0.95 + c.Foreground.C1*0.05
	c.SecondaryHover = token.SRGB(hover, hover, hover, 1)
	c.Outline, c.OutlineBorder, c.OutlineHover = c.Background, c.Border, c.Muted
	c.ToggleOutline, c.GhostHover = c.Background, c.Muted
	c.SwitchThumbOff, c.SwitchThumbOn = c.Popover, c.Popover
	c.SegmentSelected, c.SegmentInactiveInk = c.Background, c.Foreground.Alpha(.6)
	c.ScrollThumb, c.ScrollThumbHeld = c.Border, c.Ring
	c.DestructiveSoft, c.DestructiveHover = c.Destructive.Alpha(.10), c.Destructive.Alpha(.20)
	c.Quote, c.CalloutInk = c.PaperInk.Alpha(0.82), c.PaperInk
	c.GlassTint = c.Paper
	// The stock Craft stylesheet uses the editor's base tokens. Dark sRGB
	// values follow theme.rs's OKLab adaptation. The divider and toolbar hover
	// share a six-percent overlay.
	headerHover := c.ControlPressed.WithAlpha(.06)
	c.CodeBlock = token.CodeBlockColors{
		Gutter: pick(0xf8f8f8, 0x212121), GutterLine: pick(0xe8e8e8, 0x2c2c2c),
		Border: pick(0xeaebeb, 0x292a2a), HoverBorder: pick(0xc9cacb, 0x414142),
		LineNumber: pick(0xc2c2c3, 0x474748), Caption: pick(0x7e8287, 0x797d82),
		CaptionPlaceholder: pick(0x9c9fa0, 0x616465), Text: pick(0x4c4d50, 0xaeb0b3),
		ToolText: rgb(0x737477), Icon: pick(0x191919, 0xcaced0),
		Divider: headerHover, Hover: headerHover, Pressed: pick(0x1f2329, 0xdbe0e9).WithAlpha(.20),
	}
	if mode == token.Dark {
		c.RaisedHover = white.WithAlpha(0.06)
		c.Border, c.Input = white.WithAlpha(0.10), white.WithAlpha(0.15)
		c.Control, c.ControlHover = c.Input.Alpha(0.30), c.Input.Alpha(0.50)
		c.Outline, c.OutlineBorder, c.OutlineHover = c.Control, c.Input, c.ControlHover
		c.ToggleOutline, c.GhostHover = black.WithAlpha(0), c.Muted.Alpha(.5)
		c.SwitchThumbOff, c.SwitchThumbOn = c.Foreground, c.PrimaryForeground
		c.SegmentSelected, c.SegmentInactiveInk = c.Control, c.MutedForeground
		c.ScrollThumb, c.ScrollThumbHeld = c.Foreground.Alpha(.10), c.Foreground.Alpha(.35)
		c.DestructiveSoft, c.DestructiveHover = c.Destructive.Alpha(.20), c.Destructive.Alpha(.30)
		c.GlassHighlight = white.WithAlpha(0.18)
		c.CodeBlock.ToolText = c.MutedForeground
	}
	// Craft's .token.* colors (themes.rs), with the sRGB results of theme.rs's
	// OKLab lightness adaptation for the dark preset.
	c.Syntax = token.SyntaxColors{
		Comment: pick(0x8d9096, 0x6d7076), Keyword: pick(0xb2565c, 0xc4666b),
		String: pick(0x89713a, 0x9d854e), Number: pick(0x9759b3, 0xa668c3),
		Type: pick(0x3878b1, 0x4c8cc6), Function: pick(0x5f7e43, 0x749458),
	}
	c.Syntax.Tag, c.Syntax.Literal, c.Syntax.Attribute = c.Syntax.Keyword, c.Syntax.Number, c.Syntax.Type
	// Blue, lime, yellow, orange, rose, pink, purple, cyan, sky, then neutral.
	for i, row := range [...][4]uint32{
		{0xbedbff, 0x193cb8, 0x162456, 0x8ec5ff}, {0xd8f999, 0x3c6300, 0x192e03, 0x7ccf00},
		{0xfff085, 0x894b00, 0x432004, 0xf0b100}, {0xffd6a7, 0x9f2d00, 0x441306, 0xff6900},
		{0xffccd3, 0xa50036, 0x4d0218, 0xff637e}, {0xfccee8, 0xa3004c, 0x510424, 0xfb64b6},
		{0xe9d4ff, 0x6e11b0, 0x3c0366, 0xc27aff}, {0xa2f4fd, 0x005f78, 0x053345, 0x00d3f2},
		{0xb8e6fe, 0x00598a, 0x052f4a, 0x00bcff},
	} {
		pair := token.ColorPair{Fill: pick(row[0], row[2]), Ink: pick(row[1], row[3])}
		if mode == token.Dark {
			pair.Fill = pair.Fill.WithAlpha(0.6)
		}
		c.Chips[i] = pair
	}
	c.Chips[9] = token.ColorPair{Fill: c.Secondary, Ink: pick(0x6b6b6b, 0xa1a1a1)}
	return c
}
