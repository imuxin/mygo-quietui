package document

import (
	"slices"
	"time"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
)

// Only the editable properties travel through history. Folding belongs to Block.
type codeSnapshot struct {
	source, caption, language string
	wrap, named               bool
}

type codeSelection struct{ anchor, caret int }

type codeEdit struct {
	before, after codeSnapshot
	field         *string // Source or Caption on this model, nil for a host or toolbar edit
	from, to      codeSelection
}

type codeHistory struct {
	model    *Code
	current  codeSnapshot
	edits    []codeEdit
	applied  int
	revision uint64
}

// Read public properties at the point of use. This also picks up edits from a host
// using a Code literal or assigning its fields directly between frames.
func (code *Code) syncHistory() *codeHistory {
	state := codeSnapshot{source: code.Source, caption: code.Caption, language: code.Language, wrap: code.Wrap, named: code.Caption != ""}
	h := code.history
	if h != nil {
		state.named = state.named || h.current.named
	}
	if h == nil || h.model != code {
		// A host may copy a Code value to start another block.
		code.history = &codeHistory{model: code, current: state}
	} else if state != h.current {
		h.record(codeEdit{before: h.current, after: state}, false)
	}
	return code.history
}

func (h *codeHistory) record(edit codeEdit, join bool) {
	if join {
		last := &h.edits[h.applied-1]
		last.after, last.to = edit.after, edit.to
	} else {
		h.edits = slices.Delete(h.edits, h.applied, len(h.edits))
		h.edits = append(h.edits, edit)
		if len(h.edits) > 200 { // Match the native text input's undo depth.
			h.edits[0] = codeEdit{}
			h.edits = h.edits[1:]
		}
		h.applied = len(h.edits)
	}
	h.current = edit.after
	h.revision++
}

func (code *Code) replay(redo bool) (*string, codeSelection) {
	h := code.syncHistory()
	var edit codeEdit
	var selection codeSelection
	switch {
	case redo && h.applied < len(h.edits):
		edit = h.edits[h.applied]
		h.applied++
		h.current, selection = edit.after, edit.to
	case !redo && h.applied > 0:
		h.applied--
		edit = h.edits[h.applied]
		h.current, selection = edit.before, edit.from
	default:
		return nil, selection
	}
	h.revision++
	code.Source, code.Caption, code.Language, code.Wrap = h.current.source, h.current.caption, h.current.language, h.current.wrap
	return edit.field, selection
}

func codeHistoryKey(mods mygo.Modifiers, key mygo.Key) (redo, handled bool) {
	if mods&^mygo.Shift == mygo.Cmd {
		switch key {
		case mygo.KeyZ:
			return mods&mygo.Shift != 0, true
		case mygo.KeyY:
			return true, true
		}
	}
	return false, false
}

func codeHistoryCommand(e mygo.InputEvent) (redo, handled bool) {
	switch e.Kind {
	case mygo.InputCommand:
		return e.Text == "redo", e.Text == "undo" || e.Text == "redo"
	case mygo.InputKeyDown:
		return codeHistoryKey(e.Mods, e.Key)
	}
	return false, false
}

func (code *Code) handleHistory(e mygo.InputEvent) bool {
	redo, handled := codeHistoryCommand(e)
	if handled {
		code.replay(redo)
	}
	return handled
}

// The native field owns its caret and marked text for this mount. A committed
// edit goes to Code once, whichever pane happens to build first.
type codeTextView struct {
	code       *Code
	value      *string
	buffer     *mygo.TextBuffer
	published  string
	version    uint64
	selection  codeSelection
	restore    *codeSelection
	composing  bool
	separate   bool
	lastTyping time.Time
	revision   uint64
}

func (code *Code) textInput(c *mygo.Context, owner mygo.Element, value *string) mygo.Element {
	code.syncHistory()
	v := mygo.Local(owner, "code text editor", func() codeTextView { return codeTextView{} })
	if v.value != value {
		*v = codeTextView{code: code, value: value, buffer: mygo.NewTextBuffer(*value), published: *value}
	} else if v.published != *value {
		v.reset()
	}
	build := mygo.TextAreaBufferBase
	if value == &code.Caption {
		build = mygo.TextInputBufferBase
	}
	field := build(c, v.buffer)
	if v.restore != nil {
		field.SetTextSelection(v.restore.anchor, v.restore.caret)
		v.restore = nil
	}
	anchor, caret := field.TextAnchorCaret()
	after := codeSelection{anchor, caret}
	if field.Composing() {
		// Starting an IME over a selection removes it from the native buffer
		// while the replacement is still marked. Publish the whole commit once.
		v.composing = true
	} else if field.Changed() {
		v.commit(after, c.Now())
		v.composing = false
	} else if v.composing {
		// An IME may clear its preedit before committing or on cancellation.
		// Restore the original range so either path sees the committed value.
		selection := v.selection
		v.restore = &selection
		v.reset()
		c.Invalidate()
	}
	if !v.composing {
		v.selection = after
	}
	v.separate = false
	return field.ObserveInput(v.observe).OnTextKey(v.key)
}

func (v *codeTextView) commit(after codeSelection, now time.Time) {
	text := v.buffer.String()
	v.version = v.buffer.Version()
	if text == *v.value {
		return
	}
	h := v.code.syncHistory()
	next := h.current
	if v.value == &v.code.Caption {
		next.caption, next.named = text, true
	} else {
		next.source = text
	}
	typing := !v.separate && !v.composing && v.selection.anchor == v.selection.caret && after.anchor == after.caret && after.caret == v.selection.caret+1
	join := typing && !now.IsZero() && !v.lastTyping.IsZero() && v.revision == h.revision && now.Sub(v.lastTyping) < time.Second
	h.record(codeEdit{before: h.current, after: next, field: v.value, from: v.selection, to: after}, join)
	v.lastTyping = time.Time{}
	if typing {
		v.lastTyping = now
	}
	*v.value, v.published, v.revision = text, text, h.revision
}

func (v *codeTextView) reset() {
	v.buffer.Set(*v.value)
	v.version, v.published = v.buffer.Version(), *v.value
	v.composing, v.lastTyping = false, time.Time{}
}

func (v *codeTextView) replay(redo bool) {
	selection := v.selection
	if !v.composing {
		// Native text may already have arrived between two window frames.
		if v.published == *v.value && v.buffer.Version() != v.version {
			caret := max(selection.anchor, selection.caret) + v.buffer.Len() - utf8.RuneCountInString(v.published)
			v.commit(codeSelection{caret, caret}, time.Time{})
		}
		if changed, saved := v.code.replay(redo); changed == v.value {
			selection = saved
		}
	}
	v.restore = &selection
	// Menu commands go on to MyGo's built-in editor. A fresh version
	// discards that mount's queued local undo, even for an empty history.
	v.reset()
}

func (v *codeTextView) observe(e mygo.InputEvent) {
	switch e.Kind {
	case mygo.InputCommand:
		if redo, ok := codeHistoryCommand(e); ok {
			v.replay(redo)
		}
	case mygo.InputPointerDown, mygo.InputCompose:
	default:
		return
	}
	v.separate, v.lastTyping = true, time.Time{}
}

func (v *codeTextView) key(k mygo.TextKey) bool {
	if redo, ok := codeHistoryKey(k.Mods, k.Key); ok {
		v.replay(redo)
		return true
	}
	v.separate, v.lastTyping = true, time.Time{}
	return false
}
