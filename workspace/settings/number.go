package settings

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// NumberField keeps the input and both step buttons on one center line.
// The host owns validation and rounding, including fractional step sizes.
func NumberField(value *mygo.Signal[string], label string, invalid func() bool, step func(int), canStep func(int) bool) *mygo.TextInputElement {
	var input *mygo.TextInputElement
	button := func(delta int, glyph icon.Name, action string) {
		ui.IconButton(glyph, action+" "+label, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, DisabledWhen: func() bool { return !canStep(delta) }}).Style(s.Width(28), s.Height(32), s.AlignSelf(s.Center)).OnClick(func() { step(delta) })
	}
	mygo.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
		button(-1, "minus", locale.Decrease())
		input = ui.Field(value, ui.FieldProps{AriaLabel: label, Size: ui.FieldSM, InvalidWhen: invalid})
		input.Style(s.Width(72), s.TextAlign(s.Center), s.AlignSelf(s.Center))
		button(1, "plus", locale.Increase())
	})
	return input
}
