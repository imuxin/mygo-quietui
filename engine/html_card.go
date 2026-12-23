package engine

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	d "github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// HTMLCard displays inert markup. External resource loading and script
// execution are deliberately not part of the document renderer.
func HTMLCard(code *d.Code, name string, source bool, onMode func(bool)) {
	HTMLCardIn(nil, code, name, source, onMode)
}

// HTMLCardIn opens the full preview inside the supplied document pane.
func HTMLCardIn(host *ui.FullscreenHost, code *d.Code, name string, source bool, onMode func(bool)) {
	editing, full := mygo.NewSignal(source), mygo.NewSignal(false)
	draw := func() {
		file, err := Decode("preview.html", []byte(code.Source))
		if err != nil {
			mygo.Text(err.Error()).Role(mygo.RoleAlert)
			return
		}
		for _, block := range file.Page.Blocks {
			block.View()
		}
	}
	mygo.Column().Group().Style(s.Width(s.Fill), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		mygo.Show(editing, func() { d.New(code).View() }, func() {
			mygo.Box().Style(s.Width(s.Fill), s.Padding(10), s.MinHeight(76), s.Cursor(s.CursorPointer)).OnClick(func() { full.Set(true) }).Children(draw)
		})
		mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Height(42), s.PaddingX(10), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			mygo.Text(name).Style(s.FontSize(13), s.Grow(1))
			mygo.Show(editing, func() {
				ui.Button(locale.PreviewHTML(), ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM}).OnClick(func() { editing.Set(false); onMode(false) })
			}, func() {
				ui.IconButton("code", locale.EditSource()).Style(s.AlignSelf(s.Center)).OnClick(func() { editing.Set(true); onMode(true) })
				ui.IconButton("maximize", locale.ViewHTML()).Style(s.AlignSelf(s.Center)).OnClick(func() { full.Set(true) })
			})
		})
	})
	host.Bind(full, func(back, panel mygo.Element) {
		panel.Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Label(name)
		panel.Children(func() {
			ui.Button(locale.BackToText(), ui.ButtonProps{Icon: "arrow-left", Variant: ui.ButtonGhost}).OnClick(func() { full.Set(false) })
			ui.ScrollArea(nil, draw, ui.ScrollAreaProps{AriaLabel: name}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
	})
}
