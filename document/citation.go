package document

import (
	"cmp"
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Citation displays a local reference. Only an expanded preview mounts the
// referenced editor, and the host resolves IDs and guards reference cycles.
type Citation struct {
	ReadOnly       ui.ReadOnly
	Title, Summary func() string
	Preview, Open  func()
	Mode           string
	Height         float32
	Change         func(mode string, height float32)
}

func (c Citation) View() {
	mode := mygo.NewSignal(cmp.Or(c.Mode, "card"))
	height := mygo.NewSignal(cmp.Or(c.Height, float32(350)))
	commit := func() {
		if c.Change != nil {
			c.Change(mode.Peek(), height.Peek())
		}
	}
	card := mygo.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Radius(5), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.When(func() bool { return mode.Get() == "inline" }, s.BorderColor(s.Transparent)))
	hover := mygo.NewSignal(false)
	card.OnHover(hover.Set)
	card.Children(func() {
		mygo.ButtonBase().Label(c.Title).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Gap(8), s.Padding(0, 14), s.Height(func() float32 {
			if mode.Get() == "inline" {
				return 26
			}
			return 38
		}), s.Cursor(s.CursorPointer)).OnClick(c.Open).Children(func() {
			icon.Glyph("doc", 16, s.Palette.Text)
			mygo.Text(c.Title).Style(s.FontSize(14), s.FontWeight(600), s.SingleLine(true), s.When(func() bool { return mode.Get() == "inline" }, s.TextColor(s.Palette.Accent)))
		})
		mygo.Show(func() bool { return mode.Get() == "card" }, func() {
			mygo.Text(c.Summary).Style(s.MarginStart(39), s.MarginEnd(18), s.MarginBottom(10), s.MaxLines(2), s.FontSize(13), s.FixedLineHeight(19), s.TextColor(s.Palette.TextMuted))
		})
		mygo.Show(func() bool { return mode.Get() == "preview" }, func() {
			ui.ScrollArea(nil, c.Preview, ui.ScrollAreaProps{Padding: 16}).Style(s.Height(height), s.Width(s.Fill), s.PaddingY(8), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
			var start, base float32
			active := mygo.NewSignal(false)
			handle := mygo.Box().Label(locale.ResizePreview()).Style(s.Height(10), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorResizeNS)).Focusable().FocusRing(false)
			c.ReadOnly.Lock(handle)
			handle.Children(func() {
				mygo.Box().Style(s.Width(38), s.Height(3), s.Radius(2), s.Background(s.Palette.Border), s.When(active, s.Background(s.Palette.Accent))).IgnoreInput(true)
			})
			cancel := func() {
				if active.Peek() {
					active.Set(false)
					height.Set(base)
				}
			}
			mygo.Watch(mygo.Current().WindowActive().Get, func(on, _ bool) {
				if !on {
					cancel()
				}
			})
			handle.OnShortcut(0, mygo.KeyEscape, cancel).OnPointer(func(e mygo.PointerEvent) {
				switch e.Kind {
				case mygo.PointerPress:
					if e.Button == 0 {
						handle.Focus()
						start, base = e.Window.Y, height.Peek()
						active.Set(true)
					}
				case mygo.PointerMove:
					if active.Peek() {
						height.Set(min(1200, max(96, base+e.Window.Y-start)))
					}
				case mygo.PointerCancel:
					cancel()
				case mygo.PointerRelease:
					if active.Peek() {
						active.Set(false)
						if height.Peek() != base {
							commit()
						}
					}
				}
			})
		})
		mygo.Show(func() bool { return hover.Get() && !c.ReadOnly.Active() }, func() {
			mygo.Row().Style(s.Position(s.Absolute), s.Right(8), s.Top(3), s.Align(s.Center), s.Gap(4), s.Background(s.Palette.Background), s.Radius(5)).Children(func() {
				for _, v := range []struct {
					id    string
					glyph icon.Name
					label string
				}{{"inline", "view-text", locale.InlineReference()}, {"card", "view-card", locale.CardView()}, {"preview", "view-preview", locale.PreviewView()}} {
					ui.IconButton(v.glyph, v.label, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, SelectedWhen: func() bool { return mode.Get() == v.id }}).OnClick(func() {
						if mode.Peek() != v.id {
							mode.Set(v.id)
							commit()
						}
					})
				}
				ui.IconButton("maximize", locale.OpenLinkedDocument()).OnClick(c.Open)
			})
		})
	})
}

// PreviewBody omits the page header and outer drag gutter. The containing
// citation already presents the title and owns its scroll and resize handles.
func (p *Page) PreviewBody() mygo.Element {
	if p == nil || mygo.Current() == nil {
		return mygo.Element{}
	}
	r := newRenderer()
	r.page = p
	r.treeRev = p.revision()
	r.compact = true
	return r.blocks(&p.Blocks)
}
