// Palette values follow Quiet's crates/core/src/palette.rs (MIT, see ../LICENSE).
package document

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type ColorPair struct{ Text, Background string }
type TableColors struct {
	Last    ColorPair
	Used    bool
	Recent  [7]string
	Presets [8]ColorPair
}

var fontPalette = []string{"", "#8f959e", "#d83931", "#de7802", "#dc9b04", "#2ea121", "#245bdb", "#6425d0"}
var highlightPalette = []string{"", "#f2f3f5", "#fbbfbc", "#fed4a4cc", "#fff67acc", "#b7edb1cc", "#bacefdb3", "#cdb2fab3", "#dee0e3cc", "#bbbfc4", "#f76964", "#ffa53d", "#ffe928", "#62d256", "#4e83fd8c", "#935af68c"}

// Cell swatches intentionally have more contrast than the applied fill.
var cellSwatches = []string{"", "#eff0f199", "#fde2e2", "#feead2", "#ffffcc", "#d9f5d6", "#e1eaff", "#ece2fe", "#dee0e3b3", "#bbbfc480", "#fbbfbc", "#fed4a4", "#fffca3", "#b7edb1", "#bacefd", "#cdb2fa"}
var cellFills = []string{"", "#f5f6f7e6", "#fef1f1", "#fff5eb", "#fefff0", "#f0fbef", "#f0f4ff", "#f6f1fe", "#f2f3f5", "#eff0f1", "#fde2e2", "#feead2", "#ffffcc", "#d9f5d6", "#e1eaff", "#ece2fe"}
var colorNames = []string{"defaultLabel", "gray", "colorRed", "colorOrange", "colorYellow", "colorGreen", "colorBlue", "purple", "mediumGray", "darkGray", "darkRed", "darkOrange", "darkYellow", "darkGreen", "darkBlue", "darkPurple"}

func paletteColor(hex string) s.Color { c, _ := s.ParseHex(hex); return c }
func (p TableColors) last() ColorPair {
	if !p.Used {
		return ColorPair{Background: highlightPalette[4]}
	}
	return p.Last
}
func (tools *TableTools) updateColors(edit func(*TableColors)) {
	next := tools.Colors.Peek()
	edit(&next)
	if next != tools.Colors.Peek() {
		tools.Colors.Set(next)
		if tools.OnColorsChange != nil {
			tools.OnColorsChange()
		}
	}
}
func (f tableFormat) pair() ColorPair {
	r := f.sample()
	return ColorPair{storedColor(paletteColor(r.Color)), storedColor(paletteColor(r.Background))}
}
func (f tableFormat) applyPair(p ColorPair) {
	f.change(func(r *CellRun) { r.Color, r.Background = p.Text, p.Background })
	f.t.Tools.updateColors(func(c *TableColors) { c.Last, c.Used = p, true })
}

// BlockColors edits whole paragraphs independently of inline highlights.
// A nil channel leaves that part of the selection unchanged, including
// mixed colours. An empty string resets that channel to the theme default.
type BlockColors struct {
	Tools   *TableTools
	Current func() ColorPair
	Change  func(text, background *string)
}

func (b BlockColors) MenuItem() ui.MenuItem {
	return ui.MenuItem{Label: locale.ColorMenu(), Icon: "palette", Subpanel: func(_ func()) {
		ui.ScrollArea(nil, func() {
			b.Tools.palette(b.Current, func(bg bool, color string) {
				if bg {
					b.Change(nil, &color)
				} else {
					b.Change(&color, nil)
				}
			}, func() { empty := ""; b.Change(&empty, &empty) }, nil)
		}, ui.ScrollAreaProps{Padding: 10, Radius: 10, ContainScroll: true, AriaLabel: locale.BlockColor()}).Style(s.Width(230), s.MinHeight(0))
	}}
}

func (tools *TableTools) rememberColor(bg bool, color string, custom, inline bool) {
	tools.updateColors(func(c *TableColors) {
		if custom {
			i := slices.Index(c.Recent[:], color)
			if i < 0 {
				i = len(c.Recent) - 1
			}
			copy(c.Recent[1:], c.Recent[:i])
			c.Recent[0] = color
		}
		// Whole-block fills use a different palette, so they never replace
		// the quick-apply text highlight.
		if bg && !inline {
			return
		}
		c.Last, c.Used = c.last(), true
		if bg {
			c.Last.Background = color
		} else {
			c.Last.Text = color
		}
	})
}

func colorGrid(body func()) {
	mygo.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(8, s.Fr(1))), s.Gap(4)).Children(body)
}
func paletteTitle(name string) {
	mygo.Text(name).Style(s.FontSize(12), s.FixedLineHeight(20))
}
func swatch(label string, active func() bool, click func(), fill ...s.Color) mygo.Element {
	bg := s.Transparent
	if len(fill) > 0 {
		bg = fill[0]
	}
	b := mygo.ButtonBase().Label(label).OnClick(click)
	ui.SwatchStyle(b, active, bg, ui.SwatchProps{Size: 22})
	ui.Tooltip(b, label, ui.TooltipProps{Side: ui.TooltipAbove})
	return b
}
func colorSample(p ColorPair) {
	cur := theme.Bound()
	mygo.Text("A").Style(s.FontSize(14), s.FixedLineHeight(18), s.Width(18), s.Radius(2), s.TextAlign(s.Center), s.TextColor(func() s.Color {
		if c := paletteColor(p.Text); c.IsSet() {
			return c
		}
		return theme.Color(cur().Colors.Foreground)
	}), s.Background(paletteColor(p.Background)))
}
func colorTile(label, hex string, bg bool, active func() bool, pick func()) {
	fill := s.Transparent
	if bg && hex != "" {
		fill = paletteColor(hex)
	}
	b := swatch(label, active, pick, fill)
	switch {
	case !bg:
		b.Children(func() { colorSample(ColorPair{Text: hex}) })
	case hex == "":
		b.Children(func() { icon.Glyph("swatch-none", 18, s.Color{}) })
	}
}
func resetColors(reset func()) {
	ui.Button(locale.Reset(), ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeXS, Icon: "restore"}).Style(s.Width(s.Fill), s.MarginTop(7)).OnClick(reset)
}
func (t *Table) fillCells(hex string) {
	color := paletteColor(hex)
	t.transform(func(c *Cell) { c.Background = color })
}
func (f tableFormat) cellPalette() {
	open := mygo.NewSignal(false)
	button := toolButton("palette", locale.CellBackground(), "", open.Get, false)
	ui.Popover(open, button, func() {
		mygo.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			pick := func(hex string) { f.t.fillCells(hex); open.Set(false) }
			paletteTitle(locale.CellBackground())
			r, _ := f.t.Selection()
			cur := f.t.At(r.Top, r.Left).Background
			colorGrid(func() {
				for i, sw := range cellSwatches {
					colorTile(locale.Text(colorNames[i]), sw, true, func() bool { return cur == paletteColor(cellFills[i]) }, func() { pick(cellFills[i]) })
				}
			})
			resetColors(func() { pick("") })
		})
	}, ui.PopoverProps{Padding: 10, Width: 230, AriaLabel: locale.CellBackground()})
}

func (f tableFormat) textPalette() {
	colors := f.t.Tools.Colors
	open := mygo.NewSignal(false)
	mygo.Row().Style(s.Align(s.Center), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(open, s.Background(s.Palette.SurfaceHover))).Children(func() {
		quick := mygo.ButtonBase().Label(locale.ApplyLastColors()).Style(s.Width(28), s.Height(28), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Radius(5), s.Hover(s.Background(s.Palette.SurfaceHover)))
		quick.Children(func() { mygo.DynamicOn(func() ColorPair { return colors.Get().last() }, colorSample) })
		quick.OnClick(func() { f.applyPair(colors.Peek().last()) })
		ui.Tooltip(quick, locale.ApplyLastColorsH(), ui.TooltipProps{Side: ui.TooltipAbove})
		arrow := toolButton("chevron-down", locale.TextColor(), "", open.Get, false).Style(s.Width(21))
		ui.Popover(open, arrow, func() {
			f.t.Tools.palette(f.pair, func(bg bool, color string) {
				f.change(func(r *CellRun) {
					if bg {
						r.Background = color
					} else {
						r.Color = color
					}
				})
			}, func() { f.applyPair(ColorPair{}) }, f.presets)
		}, ui.PopoverProps{Width: 230, Padding: 10, AlignCenter: true, AriaLabel: locale.TextColor()})
	})
}

// The same grid, recent colours, hex picker and hover rings serve inline
// text and whole blocks. Only inline text supports saved colour pairs.
func (tools *TableTools) palette(read func() ColorPair, apply func(bool, string), reset func(), presets func(*mygo.Memo[ColorPair])) {
	custom := mygo.NewSignal(-1)
	pair := mygo.NewMemo(read)
	mygo.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		for i, title := range []string{locale.FontColor(), locale.BackgroundColor()} {
			bg := i == 1
			swatches, values := fontPalette, fontPalette
			if bg {
				swatches, values = highlightPalette, highlightPalette
				if presets == nil {
					swatches, values = cellSwatches, cellFills
				}
			}
			current := func(hex string) bool {
				p := pair.Get()
				v := p.Text
				if bg {
					v = p.Background
				}
				return paletteColor(hex) == paletteColor(v)
			}
			choose := func(hex string, recent bool) {
				color := storedColor(paletteColor(hex))
				if !recent && current(hex) {
					color = ""
				}
				apply(bg, color)
				tools.rememberColor(bg, color, recent, presets != nil)
			}
			paletteTitle(title)
			colorGrid(func() {
				for j, hex := range swatches {
					value := values[j]
					colorTile(title+" · "+locale.Text(colorNames[j]), hex, bg, func() bool { return current(value) }, func() { choose(value, false) })
				}
			})
			pick := func(hex string) { choose(hex, true) }
			mygo.DynamicOn(func() [7]string { return tools.Colors.Get().Recent }, func(recent [7]string) {
				colorGrid(func() {
					for _, hex := range recent {
						if hex != "" {
							colorTile(hex, hex, bg, func() bool { return current(hex) }, func() { pick(hex) })
						}
					}
					swatch(locale.CustomColor(title), func() bool { return custom.Get() == i }, func() {
						if custom.Peek() == i {
							custom.Set(-1)
						} else {
							custom.Set(i)
						}
					}).Children(func() { icon.Glyph("plus", 14, s.Palette.TextMuted) })
				})
			})
			mygo.Show(func() bool { return custom.Get() == i }, func() { customColors(pick) })
		}

		if presets != nil {
			mygo.Show(func() bool { return tools.Colors.Get().Used }, func() { presets(pair) })
		}
		resetColors(reset)
	})
}

func (f tableFormat) presets(pair *mygo.Memo[ColorPair]) {
	tools := f.t.Tools
	paletteTitle(locale.MyColors())
	mygo.DynamicOn(func() [8]ColorPair { return tools.Colors.Get().Presets }, func(presets [8]ColorPair) {
		colorGrid(func() {
			for i, p := range presets {
				if p == (ColorPair{}) {
					candidate := func() ColorPair {
						if cur := pair.Get(); cur != (ColorPair{}) {
							return cur
						}
						return tools.Colors.Get().last()
					}
					disabled := func() bool { return slices.Contains(presets[:], candidate()) }
					swatch(locale.SaveTheseColors(), nil, func() {
						if !disabled() {
							v := candidate()
							tools.updateColors(func(c *TableColors) { c.Presets[i] = v })
						}
					}).Disabled(disabled).Children(func() { icon.Glyph("plus", 14, s.Palette.TextMuted) })
					break
				}
				over := mygo.NewSignal(false)
				mygo.Box().Style(s.Width(22), s.Height(22)).OnHover(over.Set).Children(func() {
					swatch(locale.ApplyColorPreset(i+1), func() bool { return pair.Get() == p }, func() { f.applyPair(p) }).Children(func() { colorSample(p) })
					mygo.Show(over, func() {
						mygo.ButtonBase().Label(locale.RemoveColorPreset()).Style(s.Position(s.Absolute), s.Right(-5), s.Top(-5), s.Radius(7), s.Width(13), s.Height(13), s.Justify(s.Center), s.Align(s.Center), s.Background(s.Palette.TextMuted), s.Cursor(s.CursorPointer)).Children(func() { icon.Glyph("x", 9, s.Palette.Background) }).OnClick(func() {
							tools.updateColors(func(c *TableColors) { copy(c.Presets[i:], c.Presets[i+1:]); c.Presets[len(c.Presets)-1] = ColorPair{} })
						})
					})
				})
			}
		})
	})
}

// Twelve hues at five lightnesses followed by twelve greys.
var customSwatches = [...]string{
	"#fbb6b6", "#fbd9b6", "#fbfbb6", "#d9fbb6", "#b6fbb6", "#b6fbd9", "#b6fbfb", "#b6d9fb", "#b6b6fb", "#d9b6fb", "#fbb6fb", "#fbb6d9",
	"#ec7979", "#ecb379", "#ecec79", "#b3ec79", "#79ec79", "#79ecb3", "#79ecec", "#79b2ec", "#7979ec", "#b279ec", "#ec79ec", "#ec79b3",
	"#e23636", "#e28c36", "#e2e236", "#8ce236", "#36e236", "#36e28c", "#36e2e2", "#368ce2", "#3636e2", "#8c36e2", "#e236e2", "#e2368c",
	"#bb1b1b", "#bb6b1b", "#bbbb1b", "#6bbb1b", "#1bbb1b", "#1bbb6b", "#1bbbbb", "#1b6bbb", "#1b1bbb", "#6b1bbb", "#bb1bbb", "#bb1b6b",
	"#861313", "#864d13", "#868613", "#4d8613", "#138613", "#13864d", "#138686", "#134c86", "#131386", "#4c1386", "#861386", "#86134d",
	"#000000", "#171717", "#2e2e2e", "#464646", "#5d5d5d", "#747474", "#8b8b8b", "#a2a2a2", "#b9b9b9", "#d1d1d1", "#e8e8e8", "#ffffff",
}

func customColors(pick func(string)) {
	mygo.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(12, s.Fr(1))), s.Gap(2)).Children(func() {
		for _, hex := range customSwatches {
			mygo.ButtonBase().Label(hex).Style(s.Width(15), s.Height(15), s.Radius(3), s.Background(s.Hex(hex)), s.Cursor(s.CursorPointer), s.Hover(s.BorderWidth(1), s.BorderColor(s.Palette.Accent))).OnClick(func() { pick(hex) })
		}
	})
	value := mygo.NewSignal("")
	valid := func() string {
		hex := strings.TrimPrefix(strings.TrimSpace(value.Get()), "#")
		if len(hex) == 3 || len(hex) == 6 {
			return storedColor(paletteColor(hex))
		}
		return ""
	}
	submit := func() {
		if hex := valid(); hex != "" {
			pick(hex)
		}
	}
	cur := theme.Bound()
	mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.MarginY(4)).Children(func() {
		frame := mygo.Row().Style(
			s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(5), s.PaddingX(8),
			s.Height(func() s.Length { return s.Px(cur().Geo.SmallHeight) }),
			s.BorderWidth(1), s.BorderColor(func() s.Color { return theme.Color(cur().Colors.Input) }),
		)
		theme.SurfaceFunc(frame, func() s.Color { return theme.Color(cur().Colors.Control) }, func() float32 { return cur().Geo.ControlRadius })
		frame.Children(func() {
			mygo.Box().Style(s.Width(13), s.Height(13), s.Radius(3), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(func() s.Color { return paletteColor(valid()) }))
			ui.Field(value, ui.FieldProps{AriaLabel: locale.HexColor(), Placeholder: "#3370FF", Size: ui.FieldSM, Borderless: true}).OnSubmit(submit).Style(s.MinWidth(0), s.Grow(1), s.Basis(0)).AutoFocus()
		})
		ui.Button(locale.Confirm(), ui.ButtonProps{Size: ui.SizeSM, Variant: ui.ButtonOutline, DisabledWhen: func() bool { return valid() == "" }}).OnClick(submit)
	})
}
