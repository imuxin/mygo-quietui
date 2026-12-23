// Package token describes Quiet's design values independently of any renderer.
package token

import (
	"cmp"
	"time"
)

type Mode string

const (
	Light Mode = "light"
	Dark  Mode = "dark"
)

// Style is the visual language a theme speaks, independent of its Mode.
// Components read geometry, colors and Material from the theme, so switching
// Style restyles every component without a separate code path per style.
type Style string

const (
	// Classic is rounded and tactile: larger controls, graded primary faces
	// and soft drop shadows.
	Classic Style = "classic"
	// Clean is plain and compact: flat fills, hairline edges, tighter controls.
	Clean Style = "clean"
)

// Color retains its source color space, three components and straight alpha.
// SRGB components are normalized to [0,1]. OKLCH hue is in degrees.
type Color struct {
	Space         string
	C1, C2, C3, A float32
}

// Colors names the surfaces and the ink drawn on each of them. RaisedHover is
// distinct because the dark popover and the ordinary muted fill coincide.
type Colors struct {
	Background, Sidebar, Card, Popover, Foreground, MutedForeground                                Color
	Primary, PrimaryForeground, PrimaryHover, Secondary, SecondaryHover                            Color
	Muted, Accent, AccentForeground, RaisedHover, Border, Input, Ring                              Color
	Control, ControlHover, ControlPressed, Destructive, DestructiveSoft, DestructiveHover, Overlay Color
	Outline, OutlineBorder, OutlineHover, ToggleOutline, GhostHover                                Color
	SwitchThumbOff, SwitchThumbOn, SegmentSelected, SegmentInactiveInk                             Color
	ScrollThumb, ScrollThumbHeld                                                                   Color
	Link, Success, Warning, Selection, Code, Quote, Callout, CalloutInk                            Color
	Paper, PaperInk, GlassTint, GlassHighlight                                                     Color
	Chips                                                                                          [10]ColorPair
	CodeBlock                                                                                      CodeBlockColors
	Syntax                                                                                         SyntaxColors
}

// CodeBlockColors styles the document code block. Language colors the expanded
// language selector. ToolText colors action labels and the folded language.
type CodeBlockColors struct {
	Body, Gutter, GutterLine, Border, HoverBorder           Color
	LineNumber, Caption, CaptionPlaceholder, Text, Language Color
	ToolText, Icon, Divider, Hover, FoldHover, Pressed      Color
	Caret, Selection                                        Color
}

// ResolvedCodeBlock fills omitted code-block roles from the theme's existing
// document and control colors. An explicitly transparent color keeps its value.
func (c *Colors) ResolvedCodeBlock() CodeBlockColors {
	b := &c.CodeBlock
	ink := cmp.Or(c.PaperInk, c.Foreground)
	muted := cmp.Or(c.MutedForeground, ink)
	body := cmp.Or(b.Body, c.Code)
	border := cmp.Or(b.Border, c.Border)
	hover := cmp.Or(b.Hover, c.GhostHover, c.Accent)
	caret := cmp.Or(c.Link, ink)
	if c.Selection != (Color{}) {
		caret = c.Selection.WithAlpha(1)
	}
	return CodeBlockColors{
		Body: body, Gutter: cmp.Or(b.Gutter, body), GutterLine: cmp.Or(b.GutterLine, c.Border),
		Border: border, HoverBorder: cmp.Or(b.HoverBorder, border),
		LineNumber: cmp.Or(b.LineNumber, muted), Caption: cmp.Or(b.Caption, ink),
		CaptionPlaceholder: cmp.Or(b.CaptionPlaceholder, muted), Text: cmp.Or(b.Text, ink),
		Language: cmp.Or(b.Language, ink), ToolText: cmp.Or(b.ToolText, muted), Icon: cmp.Or(b.Icon, c.Foreground, ink),
		Divider: cmp.Or(b.Divider, c.Border), Hover: hover, FoldHover: cmp.Or(b.FoldHover, hover.Alpha(.75)),
		Pressed: cmp.Or(b.Pressed, c.ControlPressed, hover), Caret: cmp.Or(b.Caret, caret), Selection: cmp.Or(b.Selection, c.Selection),
	}
}

// SyntaxColors follows the editor stylesheet's independently editable .token.* roles.
type SyntaxColors struct {
	Comment, Keyword, Tag, String, Number, Literal, Type, Attribute, Function Color
}

type ColorPair struct{ Fill, Ink Color }

// Fonts names preferred font families. CodeBlock applies to source and line numbers.
type Fonts struct{ CodeBlock string }

// ResolvedCodeBlock falls back to the system monospace for an unset or unavailable family.
func (f Fonts) ResolvedCodeBlock() string {
	if f.CodeBlock == "" || f.CodeBlock == "monospace" {
		return "monospace"
	}
	return f.CodeBlock + ", monospace"
}

type Geometry struct {
	Radius, ControlRadius, RowRadius, CardRadius, ToastRadius                           float32
	ControlHeight, SmallHeight, LargeHeight, ToolHeight, XSHeight, MenuRow, MenuPadding float32
	Body, Caption, Spacing, TableHeader, TableRow, CellPadding                          float32
	SwitchWidth, SwitchHeight, SwitchThumb, SegmentBorderWidth                          float32
	CodeBlock                                                                           CodeBlockGeometry
	Menu                                                                                MenuGeometry
	Popover                                                                             PopoverGeometry
	Segment                                                                             SegmentGeometry
}

// SegmentGeometry lets a host size segmented controls independently of
// text fields and buttons. Omitted values use the normal control height,
// body size and inherited typography.
type SegmentGeometry struct {
	Height, FontSize, LineHeight float32
	FontWeight                   Number
	Family                       string
}

// PopoverGeometry lets hosts opt into menu-sized controls inside floating
// forms without changing the surrounding window or document typography.
// Width is for simple pickers, FormWidth for forms with editable fields.
type PopoverGeometry struct {
	Width, FormWidth, Padding, Gap float32
	ControlHeight, SmallHeight     float32
}

// MenuGeometry sizes popup menus, context menus, and select lists. Unset
// fields resolve to Quiet's defaults via ResolvedMenu.
type MenuGeometry struct {
	Family                                                    string
	FontWeight                                                Number
	Width, RowHeight, LabelHeight, Padding, Radius, RowRadius float32
	FontSize, LineHeight, ShortcutSize, IconSize              float32
	Gap, PaddingX, SeparatorMargin                            float32
}

// ResolvedMenu supplies Quiet's menu metrics for themes that leave Menu fields
// unset. Explicitly authored Menu fields override those defaults.
func (g Geometry) ResolvedMenu() MenuGeometry {
	fontSize := cmp.Or(g.Menu.FontSize, g.Body, 14)
	return MenuGeometry{
		Family: g.Menu.Family, FontWeight: g.Menu.FontWeight,
		Width:           cmp.Or(g.Menu.Width, 224),
		RowHeight:       cmp.Or(g.Menu.RowHeight, g.MenuRow, 32),
		LabelHeight:     cmp.Or(g.Menu.LabelHeight, 28),
		Padding:         cmp.Or(g.Menu.Padding, g.MenuPadding, 4),
		Radius:          cmp.Or(g.Menu.Radius, g.ControlRadius, 10),
		RowRadius:       cmp.Or(g.Menu.RowRadius, g.RowRadius, 8),
		FontSize:        fontSize,
		LineHeight:      cmp.Or(g.Menu.LineHeight, fontSize+6),
		ShortcutSize:    cmp.Or(g.Menu.ShortcutSize, g.Caption, 12),
		IconSize:        cmp.Or(g.Menu.IconSize, 16),
		Gap:             cmp.Or(g.Menu.Gap, 8),
		PaddingX:        cmp.Or(g.Menu.PaddingX, 8),
		SeparatorMargin: cmp.Or(g.Menu.SeparatorMargin, 4),
	}
}

// CodeBlockGeometry measures the document code block in points inside its 1 pt
// border. HeaderInset applies to the top and trailing edge of the 32 pt header.
// NumberInset is trailing padding inside NumberWidth. ColumnGap follows that box.
// WrapDivider is the signed right inset of the 1 pt divider inside the wrap
// button. Negative values place its right edge beyond the button's right edge.
type CodeBlockGeometry struct {
	Radius, HeaderInset, CaptionStart, CaptionHeight, FoldStart, FoldedHeight float32
	BodyTop, BodyEnd, BodyBottom, NumberWidth, NumberInset, ColumnGap         float32
	FontSize, LineHeight, NumberSize, ToolIcon, WrapDivider                   float32
}

// ResolvedCodeBlock supplies Craft metrics for themes predating CodeBlock.
// A populated layout retains its zero insets and square corners.
func (g *Geometry) ResolvedCodeBlock() CodeBlockGeometry {
	if g.CodeBlock != (CodeBlockGeometry{}) {
		return g.CodeBlock
	}
	return CodeBlockGeometry{
		Radius: 6, HeaderInset: 6, CaptionStart: 46, CaptionHeight: 28, FoldStart: 6, FoldedHeight: 36,
		BodyTop: 36, BodyEnd: 16, BodyBottom: 12, NumberWidth: 36, NumberInset: 9, ColumnGap: 10,
		FontSize: 13, LineHeight: 20, NumberSize: 12, ToolIcon: 14, WrapDivider: -3,
	}
}

// Number is a unitless DTCG number. Geometry is measured separately in points.
type Number float64

// Opacity multiplies the associated ink's own alpha.
type Opacity struct{ SwitchTrackOff, InvalidEdge, InvalidHalo Number }

// SceneFilter applies CSS invert followed by hue-rotate to authored sRGB colors.
// Invert ranges from 0 to 1. The zero filter preserves the original colors.
type SceneFilter struct{ Invert, HueRotateDegrees Number }

type Shadow struct {
	X, Y, Blur, Spread float32
	Color              Color
}

// Elevation holds the edge ring independently of the cast shadows.
type Elevation struct {
	Ring      Color
	RingWidth float32
	Layers    [2]Shadow
}

// Raised lifts a graded primary face. Flat styles leave it zero.
type Shadows struct{ Plane, XS, Small, Rest, Raised, Frame, Sheet, Toast, Popover, Dialog Elevation }

// Material is the finish of raised control faces. A zero role paints the flat
// semantic fill; see Theme.ResolvedMaterial for the roles a Classic theme derives.
type Material struct {
	// PrimaryTop and PrimaryBottom grade the primary face from top to bottom,
	// and the Hover pair replaces them under the pointer.
	PrimaryTop, PrimaryBottom, PrimaryHoverTop, PrimaryHoverBottom Color
	// PrimaryEdgeTop and PrimaryEdgeBottom grade the primary face's 1 pt edge.
	PrimaryEdgeTop, PrimaryEdgeBottom Color
	// PressScale shrinks a pressed button around its center. Zero nudges it
	// down by one point instead.
	PressScale Number
}

// Motion holds the shared rhythm (Fast, Normal, Slow with the Standard and
// Emphasized cubic-bezier curves) and the timings of individual components.
type Motion struct {
	Fast, Normal, Slow     time.Duration
	Standard, Emphasized   [4]Number
	Switch, Hover, Menu    time.Duration
	ScrollHold, ScrollFade time.Duration
	ToastFade              time.Duration
	// TooltipDelay is the hover delay. Zero shows a tooltip immediately.
	TooltipDelay time.Duration
}

type Theme struct {
	ID, Name, Group string
	Mode            Mode
	Style           Style
	Colors          Colors
	Material        Material
	Fonts           Fonts
	Geo             Geometry
	Opacity         Opacity
	BoardFilter     SceneFilter
	Shadows         Shadows
	Motion          Motion
}

// ResolvedMaterial fills a Classic theme's omitted primary roles from
// Colors.Primary, so a recolored clone keeps a matching grade and edge.
// Explicit roles keep their values. Other styles return Material unchanged.
func (t *Theme) ResolvedMaterial() Material {
	m := t.Material
	if t.Style != Classic {
		return m
	}
	p, white, black := t.Colors.Primary, SRGB(1, 1, 1, 1), SRGB(0, 0, 0, 1)
	// Light faces brighten a dark ink toward the top; dark faces grade a
	// light ink from white down to slightly below itself.
	top, bottom, hoverTop, hoverBottom := p.Mix(white, .13), p.Mix(white, .05), p.Mix(white, .19), p.Mix(white, .10)
	edgeTop, edgeBottom := p.Mix(white, .22), p.Mix(black, .05)
	if t.Mode == Dark {
		top, bottom, hoverTop, hoverBottom = p.Mix(white, .40), p.Mix(black, .03), white, p.Mix(white, .20)
		edgeTop, edgeBottom = white, p.Mix(black, .10)
	}
	m.PrimaryTop, m.PrimaryBottom = cmp.Or(m.PrimaryTop, top), cmp.Or(m.PrimaryBottom, bottom)
	m.PrimaryHoverTop, m.PrimaryHoverBottom = cmp.Or(m.PrimaryHoverTop, hoverTop), cmp.Or(m.PrimaryHoverBottom, hoverBottom)
	m.PrimaryEdgeTop, m.PrimaryEdgeBottom = cmp.Or(m.PrimaryEdgeTop, edgeTop), cmp.Or(m.PrimaryEdgeBottom, edgeBottom)
	m.PressScale = cmp.Or(m.PressScale, .97)
	return m
}

// Clone yields an independent, editable copy of a read-only preset.
func (t *Theme) Clone() *Theme {
	if t == nil {
		return nil
	}
	copy := *t
	return &copy
}
