package document

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/editor"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// MultiCursorCommand maps the Quiet editing shortcuts. The same mapping is
// used when entering from a paragraph and while the editor owns the keys.
func MultiCursorCommand(mods mygo.Modifiers, key mygo.Key) (native.Command, bool) {
	switch {
	case mods == mygo.Cmd && key == mygo.KeyD:
		return native.SelectNext, true
	case mods == mygo.Cmd|mygo.Shift && key == mygo.KeyL:
		return native.SelectAllMatches, true
	case mods == mygo.Cmd|mygo.Alt && key == mygo.KeyUp:
		return native.AddCursorAbove, true
	case mods == mygo.Cmd|mygo.Alt && key == mygo.KeyDown:
		return native.AddCursorBelow, true
	case mods == mygo.Alt|mygo.Shift && key == mygo.KeyI:
		return native.SplitSelectionIntoLines, true
	}
	return native.NoCommand, false
}

// MultiEditor creates a retained native text editor with Quiet's prose
// metrics. The caller owns the buffer. Edits are delivered only once the
// input method commits, as an immutable snapshot that can cross threads.
func MultiEditor(state *native.State, onChange func(native.Snapshot)) mygo.Element {
	if state == nil {
		state = &native.State{}
	}
	if state.Buffer == nil {
		state.Buffer = native.NewBuffer("")
	}
	if state.Label == "" {
		state.Label = locale.Body()
	}
	if state.Font.Family == "" {
		state.Font.Family = "system-ui"
	}
	if state.Font.Size <= 0 {
		state.Font.Size = 16
	}
	if state.LineHeight <= 0 {
		state.LineHeight = 1.625
	}
	state.NoActiveLine = true
	state.NoIndentGuides = true
	state.NoStickyScroll = true
	state.NoScrollPastEnd = true
	state.NoFolding = true
	state.SoftWrap = true
	state.WrapIndent = native.WrapIndentNone
	state.MultiCursorModifier = mygo.Alt
	state.LineNumbers = native.LineNumbersOff
	cmd, _ := MultiCursorCommand(mygo.Alt|mygo.Shift, mygo.KeyI)
	binding := native.Binding{Mods: mygo.Alt | mygo.Shift, Key: mygo.KeyI, Command: cmd}
	if !hasBinding(state.Bindings, binding) {
		state.Bindings = append(state.Bindings, binding)
	}
	cur := theme.Bound()
	el := native.View(state).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Padding(0), s.BorderWidth(0)).FocusRing(false)
	current := state.Buffer.Version()
	if onChange != nil {
		mygo.Watch(func() uint64 {
			version := state.Version()
			if state.Composing() {
				return current
			}
			return version
		}, func(version, _ uint64) {
			if version != current {
				current = version
				onChange(state.Buffer.Snapshot())
			}
		})
	}
	mygo.Watch(cur, func(t, _ *token.Theme) {
		state.Theme = &native.Theme{Background: theme.Color(t.Colors.Background), Text: theme.Color(t.Colors.PaperInk), Cursor: theme.Color(t.Colors.Link), Selection: theme.Color(t.Colors.Selection)}
		state.Refresh()
	})
	return el
}

func hasBinding(bs []native.Binding, key native.Binding) bool {
	for _, b := range bs {
		if b.Mods == key.Mods && b.Key == key.Key {
			return true
		}
	}
	return false
}

// MarkdownEditor mounts source with Markdown highlighting and native
// multi-selection, including Alt-click and Alt-Shift rectangular selection.
func MarkdownEditor(value *mygo.Signal[string]) mygo.Element {
	if value == nil {
		value = mygo.NewSignal("")
	}
	state := &native.State{Buffer: native.NewBuffer(value.Peek()), Placeholder: locale.Body()}
	state.Buffer.SetLanguage(native.LanguageFor("note.md"))
	published := value.Peek()
	el := MultiEditor(state, func(s native.Snapshot) { published = s.String(); value.Set(published) })
	mygo.Watch(value.Get, func(text, _ string) {
		if published != text {
			published = text
			state.Buffer.Set(text)
		}
	})
	return el
}
