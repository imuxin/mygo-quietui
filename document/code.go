package document

import (
	s "github.com/egoist/mygo/style"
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
	code       *Code
	block      *Block
	box        mygo.Element
	boxHovered *mygo.Signal[bool]
	boxWidth   func() float32
	getTheme   func() *token.Theme
	codeRev    *mygo.Signal[uint64]
	blockRev   *mygo.Signal[uint64]
}

func (h codeHeader) geo() token.CodeBlockGeometry { return h.getTheme().Geo.ResolvedCodeBlock() }
func (h codeHeader) colors() token.CodeBlockColors {
	return h.getTheme().Colors.ResolvedCodeBlock()
}

func (code *Code) draw(v blockView) {
	getTheme := v.getTheme
	codeRev := code.revision()
	block := v.b
	blockRev := block.revision()

	boxHovered := mygo.NewSignal(false)
	open := mygo.NewSignal(false)
	focusSource := mygo.NewSignal(false)

	isFolded := func() bool {
		blockRev.Get()
		return block.Folded
	}

	var box mygo.Element
	var boxSize mygo.Reader[mygo.Size]
	boxWidth := func() float32 {
		if boxSize == nil {
			return 0
		}
		return boxSize.Get().Width
	}

	h := codeHeader{
		code: code, block: block, boxHovered: boxHovered, boxWidth: boxWidth,
		getTheme: getTheme, codeRev: codeRev, blockRev: blockRev,
	}

	box = mygo.Column().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.Clip),
		s.Radius(func() float32 { return h.geo().Radius }),
		s.Background(func() s.Color { return theme.Color(h.colors().Body) }),
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			c := h.colors()
			attrs := []s.Attr{s.BorderColor(theme.Color(c.Border))}
			if !isFolded() {
				attrs = append(attrs, s.Hover(s.BorderColor(theme.Color(c.HoverBorder))))
			}
			if h.toolbarOnSecondRow(boxWidth()) {
				attrs = append(attrs, s.Padding(22, 0, 0, 0))
			}
			return s.Of(attrs...)
		}),
	).Role(mygo.RoleGroup).Focusable().TabStop(false).Label(func() string {
		codeRev.Get()
		return "代码块 " + code.Caption
	}).OnHover(boxHovered.Set)

	h.box = box
	boxSize = box.Size()

	var captionEl *mygo.TextInputElement
	var sourceEl *mygo.TextAreaElement

	// Box-level undo/redo handles focus on non-input controls inside the code block
	// (such as the language button or fold disclosure). MyGo routes Edit menu
	// commands ("undo"/"redo") on non-editors to these shortcuts automatically.
	box.OnShortcut(mygo.Cmd, mygo.KeyZ, func() {
		if open.Peek() || (captionEl != nil && captionEl.Focused()) || (sourceEl != nil && sourceEl.Focused()) {
			return
		}
		code.replay(false)
	})
	box.OnShortcut(mygo.Cmd|mygo.Shift, mygo.KeyZ, func() {
		if open.Peek() || (captionEl != nil && captionEl.Focused()) || (sourceEl != nil && sourceEl.Focused()) {
			return
		}
		code.replay(true)
	})
	box.OnShortcut(mygo.Cmd, mygo.KeyY, func() {
		if open.Peek() || (captionEl != nil && captionEl.Focused()) || (sourceEl != nil && sourceEl.Focused()) {
			return
		}
		code.replay(true)
	})

	// Close language picker if block folds.
	mygo.Watch(isFolded, func(folded, _ bool) {
		if folded && open.Peek() {
			open.Set(false)
		}
	})

	// Support entering cell edit mode on a code block inside a table cell.
	if v.editCell != nil && v.editFocus != nil {
		mygo.Watch(func() bool {
			return v.editCell() && v.editFocus.get()
		}, func(want, _ bool) {
			if want && (v.editPaneFocused == nil || v.editPaneFocused()) && v.editFocus.peek() {
				v.editFocus.clear()
				if block.Folded {
					block.Folded = false
					block.bump()
				}
				focusSource.Set(true)
			}
		})
	}

	box.Children(func() {
		header := mygo.Row().Key("code header").Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(32),
			s.Padding(func() s.Edges {
				start, end, _ := h.headerInsets(boxWidth())
				// Center the row at y=19, the center of the fold button.
				return s.Pad(6, end, 0, start)
			}),
			s.Align(s.Center), s.ZIndex(1),
		)

		requestSource := func() {
			if block.Folded {
				block.Folded = false
				block.bump()
			}
			focusSource.Set(true)
		}

		header.Children(func() {
			captionEl = h.caption(func() float32 {
				_, _, gap := h.headerInsets(boxWidth())
				return gap
			}, requestSource)
		})

		h.fold(block)

		mygo.Show(isFolded, func() {
			mygo.Box().Style(
				s.Height(func() float32 { return h.geo().FoldedHeight }),
				s.NoShrink(true),
			)
		}, func() {
			if !code.HideLineNumbers {
				mygo.Show(func() bool {
					c := h.colors()
					return c.Gutter.A > 0 || c.GutterLine.A > 0
				}, func() {
					mygo.Box().Style(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0),
						s.Width(func() float32 { return h.geo().NumberWidth }),
						s.ZIndex(-1),
						s.Background(func() s.Color { return theme.Color(h.colors().Gutter) }),
						s.BorderColor(func() s.Color { return theme.Color(h.colors().GutterLine) }),
						s.BorderWidth(0, 1, 0, 0),
					).IgnoreInput(true).AccessHidden(true)
				})
			}
		})

		sourceBody, srcInput := code.sourceView(v, h.geo, h.colors, focusSource)
		sourceEl = srcInput
		if v.editCell == nil {
			sourceBody.OnShortcut(0, mygo.KeyEscape, func() {
				box.Focus(mygo.FocusOptions{PreventScroll: true})
			})
		}

		header.Children(func() {
			h.tools(open, isFolded, func() bool {
				return !isFolded() && sourceBody.FocusWithin()
			})
		})
	})
}

func (h codeHeader) caption(gap func() float32, focusSource func()) *mygo.TextInputElement {
	field := h.code.captionInput()
	field.Key("caption").Label("代码块名称").FocusRing(false)
	showPrompt := func() bool {
		h.codeRev.Get()
		return (h.code.history != nil && h.code.history.current.named) || field.Focused()
	}
	field.Placeholder(func() string {
		if showPrompt() {
			return "请输入代码块名称"
		}
		return "代码块"
	})
	captionHeight := func() float32 { return h.geo().CaptionHeight }
	field.Style(
		s.Grow(1), s.Basis(0), s.MinWidth(0),
		s.Height(captionHeight),
		s.MarginEnd(gap), s.Padding(0),
		s.FontSize(13), s.FontWeight(400), s.FixedLineHeight(captionHeight),
		s.TextColor(func() s.Color { return theme.Color(h.colors().Caption) }),
		s.CaretColor(func() s.Color { return theme.Color(h.colors().Caret) }),
		s.SelectionColor(func() s.Color { return theme.Color(h.colors().Selection) }),
		s.PlaceholderColor(func() s.Color {
			if showPrompt() {
				return theme.Color(h.colors().CaptionPlaceholder)
			}
			return theme.Color(h.colors().Caption)
		}),
	)
	field.OnSubmit(focusSource)
	field.OnShortcut(0, mygo.KeyDown, focusSource)
	field.OnShortcut(0, mygo.KeyEscape, focusSource)
	return field
}

// Quiet acts on primary down. MyGo also delivers a native click on release,
// while keyboard and accessibility activation deliver a click on their own.
func (h codeHeader) onPress(button mygo.Element, activate func()) mygo.Element {
	var pressedByPointer bool
	press := func() {
		activate()
		h.code.syncHistory() // Pointer-down actions can change Wrap between frames.
	}
	button.OnPointer(func(e mygo.PointerEvent) {
		if e.Button != 0 {
			return
		}
		switch e.Kind {
		case mygo.PointerPress:
			pressedByPointer = true
			press()
		case mygo.PointerCancel:
			pressedByPointer = false
		}
	}).OnClick(func() {
		if pressedByPointer {
			pressedByPointer = false
			return
		}
		press()
	}).Style(s.Cursor(s.CursorPointer))
	return button
}

func (h codeHeader) fold(block *Block) {
	isFolded := func() bool {
		h.blockRev.Get()
		return block.Folded
	}
	var button mygo.Element
	button = mygo.ButtonBase().Key("code fold").Style(
		s.Position(s.Absolute),
		s.Top(7), s.Height(24), s.ZIndex(2),
		s.Left(func() float32 {
			if h.toolbarOnSecondRow(h.boxWidth()) {
				return 0
			}
			return h.geo().FoldStart
		}),
		s.Width(func() float32 {
			if h.toolbarOnSecondRow(h.boxWidth()) {
				return 16
			}
			return 24
		}),
		mygo.LiveOpacity(func() float32 {
			if !isFolded() && !h.boxHovered.Get() && !(button.Valid() && button.FocusVisible()) {
				return 0
			}
			return 1
		}),
	).FocusRing(false).Label(func() string {
		if isFolded() {
			return "展开代码块"
		}
		return "折叠代码块"
	}).Expanded(func() bool { return !isFolded() })

	h.onPress(button, func() {
		block.Folded = !block.Folded
		block.bump()
	})

	button.Group()
	button.Children(func() {
		tile := mygo.Box().Style(
			s.Width(16), s.Height(16), s.Radius(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				hover := theme.Color(h.colors().FoldHover)
				return s.Of(
					s.Hover(s.Background(hover)),
					s.GroupFocusWithin(s.Background(hover)),
				)
			}),
		)
		tile.Children(func() {
			mygo.DynamicOn(isFolded, func(folded bool) {
				name := icon.Name("code-fold-down")
				if folded {
					name = "code-fold-right"
				}
				icon.Glyph(name, 12, s.Color{}).Style(
					s.TextColor(func() s.Color { return theme.Color(h.colors().Icon) }),
				).IgnoreInput(true)
			})
		})
	})
}
