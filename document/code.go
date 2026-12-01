package document

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// Code retains the original text, including blank lines. Mermaid has the same source view as Quiet.
type Code struct {
	Language, Caption, Source string
	Wrap, HideLineNumbers     bool
	history                   *codeHistory
}

type codeHeader struct {
	c      *mygo.Context
	code   *Code
	box    mygo.Element
	g      token.CodeBlockGeometry
	colors token.CodeBlockColors
}

func (code *Code) draw(v blockView) {
	c := v.c
	g, colors := v.t.Geo.ResolvedCodeBlock(), v.t.Colors.ResolvedCodeBlock()
	box := mygo.Column(c).FillWidth().MinWidth(0).Radius(g.Radius).Clip().Background(theme.Color(colors.Body)).
		Role(mygo.RoleGroup).Focusable().TabStop(false).Label("代码块 " + code.Caption)
	box.HandleInput(code.handleHistory)
	if box.Shortcut(mygo.Cmd, mygo.KeyZ) {
		code.replay(false)
	}
	redo := box.Shortcut(mygo.Cmd|mygo.Shift, mygo.KeyZ)
	if box.Shortcut(mygo.Cmd, mygo.KeyY) || redo {
		code.replay(true)
	}
	h := codeHeader{c: c, code: code, box: box, g: g, colors: colors}
	open := mygo.Local(box, "language picker", func() bool { return false })
	box.Children(func() {
		start, end, gap := h.headerInsets(code)
		header := mygo.Row(c.Key("code header")).Absolute().Left(0).Right(0).Top(0).Height(32).
			Padding(g.HeaderInset, end, 0, start).AlignItems(mygo.Center).ZIndex(1)
		var focusSource bool
		header.Children(func() { focusSource = h.caption(gap) })
		if v.editCell && v.editFocus != nil && *v.editFocus {
			focusSource = true
			*v.editFocus = false
		}
		if focusSource {
			v.b.Folded = false
		}
		h.fold(v.b)
		border := colors.Border
		if v.b.Folded {
			*open = false
			mygo.Box(c).Height(g.FoldedHeight).Shrink(0)
		} else {
			if box.Hovered() {
				border = colors.HoverBorder
			}
			if !code.HideLineNumbers && (colors.Gutter.A > 0 || colors.GutterLine.A > 0) {
				mygo.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(g.NumberWidth).ZIndex(-1).
					Background(theme.Color(colors.Gutter)).BorderWidth(0, 1, 0, 0).BorderColor(theme.Color(colors.GutterLine)).
					IgnoreInput(true).AccessHidden(true)
			}
		}
		box.Border(1, theme.Color(border))
		source := code.sourceView(v, g, colors, focusSource)
		if !v.editCell && source.Shortcut(0, mygo.KeyEscape) {
			box.Focus(mygo.FocusOptions{PreventScroll: true})
		}
		header.Children(func() {
			h.tools(code, open, v.b.Folded, !v.b.Folded && source.FocusWithin())
			code.syncHistory() // The language picker can commit while its options are built.
		})
	})
}

func (h codeHeader) caption(gap float32) bool {
	field := h.code.textInput(h.c.Key("caption"), h.box, &h.code.Caption).Grow(1).Basis(0).MinWidth(0).Height(h.g.CaptionHeight).
		MarginEnd(gap).Padding(0).FontSize(13).FontWeight(400).FixedLineHeight(30).TextColor(theme.Color(h.colors.Caption)).
		CaretColor(theme.Color(h.colors.Caret)).SelectionColor(theme.Color(h.colors.Selection)).FocusRing(false).Label("代码块名称")
	if h.code.history.current.named || field.Focused() {
		field.Placeholder("请输入代码块名称").PlaceholderColor(theme.Color(h.colors.CaptionPlaceholder))
	} else {
		field.Placeholder("代码块").PlaceholderColor(theme.Color(h.colors.Caption))
	}
	return field.Submitted() || field.Shortcut(0, mygo.KeyDown) || field.Shortcut(0, mygo.KeyEscape)
}

// Quiet acts on primary down. MyGo also delivers a native click on release,
// while keyboard and accessibility activation deliver a click on their own.
func (h codeHeader) onPress(button mygo.Element, activate func()) mygo.Element {
	pointerUp := mygo.Local(button, "pointer release", func() bool { return false })
	press := func() {
		activate()
		h.code.syncHistory() // Pointer-down actions can change Wrap between frames.
	}
	button.HandleInput(func(e mygo.InputEvent) bool {
		if h.code.handleHistory(e) {
			return true
		}
		if e.Button != 0 {
			return false
		}
		switch e.Kind {
		case mygo.InputPointerDown:
			press()
			return true
		case mygo.InputPointerUp:
			*pointerUp = true
		}
		return false
	})
	if button.Clicked() && !*pointerUp {
		press()
	}
	*pointerUp = false
	return button.Cursor(mygo.CursorPointer)
}

func (h codeHeader) fold(block *Block) {
	button := mygo.ButtonBase(h.c.Key("code fold")).Absolute().Left(h.g.FoldStart).Top(7).Size(24, 24).ZIndex(2).FocusRing(false)
	if h.toolbarOnSecondRow() {
		button.Left(0).Width(16)
	}
	h.onPress(button, func() { block.Folded = !block.Folded })
	name, label := icon.Name("code-fold-down"), "折叠代码块"
	if block.Folded {
		name, label = "code-fold-right", "展开代码块"
	}
	button.Label(label).Expanded(!block.Folded)
	if !block.Folded && !h.box.Hovered() && !button.FocusVisible() {
		button.Opacity(0)
	}
	button.Children(func() {
		tile := mygo.Box(h.c).Size(16, 16).Radius(4).Center()
		if tile.Hovered() || button.FocusVisible() {
			tile.Background(theme.Color(h.colors.FoldHover))
		}
		tile.Children(func() { icon.Glyph(h.c, name, 12, theme.Color(h.colors.Icon)).IgnoreInput(true) })
	})
}
