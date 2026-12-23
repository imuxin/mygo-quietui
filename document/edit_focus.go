package document

import "github.com/imuxin/mygo-quietui/ui/locale"

import mygo "github.com/egoist/mygo/ui"

// RangeFocus owns keyboard and system Edit menu commands while the selection
// spans independent text fields. A native text field takes over after insertion.
type RangeFocus struct {
	CommandFunc func(string) bool
	Replace     func(string)
	Preview     *mygo.Signal[string]
	Box         mygo.Element
}

func (r *RangeFocus) InsertText(text string, _ bool, _, _ int)     { r.Preview.Set(""); r.Replace(text) }
func (r *RangeFocus) Compose(text string, _ int, _ bool, _, _ int) { r.Preview.Set(text) }
func (r *RangeFocus) EndComposition()                              { r.Preview.Set("") }
func (r *RangeFocus) TextInputState() mygo.TextInputState {
	return mygo.TextInputState{Caret: r.Box.Bounds(), Text: r.Preview.Peek(), Multiline: true}
}
func (r *RangeFocus) Command(name string, run bool) bool {
	switch name {
	case "selectAll", "copy", "cut", "paste", "pasteAndMatchStyle", "delete", "undo", "redo":
		return !run || r.CommandFunc(name)
	}
	return false
}
func (r *RangeFocus) Mount() {
	r.Preview = mygo.NewSignal("")
	r.Box = mygo.Box().TextClient(r).Label(locale.TextSelection()).TabStop(false).FocusRing(false)
	r.Box.OnKey(func(k mygo.KeyEvent) bool {
		if k.Mods == mygo.Cmd {
			switch k.Key {
			case mygo.KeyC:
				return r.CommandFunc("copy")
			case mygo.KeyX:
				return r.CommandFunc("cut")
			case mygo.KeyV:
				return r.CommandFunc("paste")
			case mygo.KeyA:
				return r.CommandFunc("selectAll")
			}
		}
		if k.Mods == 0 {
			switch k.Key {
			case mygo.KeyEscape, mygo.KeyLeft, mygo.KeyRight, mygo.KeyUp, mygo.KeyDown:
				return r.CommandFunc("cancel")
			case mygo.KeyDelete, mygo.KeyBackspace, mygo.KeyEnter:
				return r.CommandFunc("delete")
			}
		}
		return false
	})
}
