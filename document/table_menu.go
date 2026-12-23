package document

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// TableActions is retained for existing hosts of table and database menus.
type TableActions = BlockActions

func (t *Table) BlockMenu(a TableActions) []ui.MenuItem {
	return a.menu(BlockMenuOptions{}, t.layoutMenu())
}

func DatabaseMenu(a TableActions) []ui.MenuItem {
	return a.Menu(BlockMenuOptions{})
}

func (t *Table) layoutMenu() []ui.MenuItem {
	caption := locale.AddTitle()
	if t.Caption != "" {
		caption = locale.EditTitle()
	}
	return []ui.MenuItem{
		{Label: locale.HeaderRow(), Icon: "header-row", Kind: ui.MenuSwitch, CheckedWhen: func() bool { t.revision().Get(); return t.HeaderRows > 0 }, OnSelect: func() {
			t.checkpoint()
			if t.HeaderRows > 0 {
				t.HeaderRows = 0
			} else {
				t.HeaderRows = 1
			}
			t.bump()
		}},
		{Label: locale.HeaderColumn(), Icon: "header-col", Kind: ui.MenuSwitch, CheckedWhen: func() bool { t.revision().Get(); return t.HeaderColumn }, OnSelect: func() {
			t.checkpoint()
			t.HeaderColumn = !t.HeaderColumn
			t.bump()
		}},
		{Label: locale.DistributeColumnsEvenly(), Icon: "distribute-cols", OnSelect: t.distribute},
		{Label: caption, Icon: "caption", OnSelect: func() {
			t.ClearSelection()
			mygo.Current().Post(func() { t.editCaption().Set(true) })
		}},
	}
}

func (t *Table) distribute() {
	if len(t.widths) < 2 {
		return
	}
	var total float32
	for _, w := range t.widths {
		total += w
	}
	width := total / float32(len(t.widths))
	if !slices.ContainsFunc(t.widths, func(w float32) bool { return w != width }) {
		return
	}
	t.checkpoint()
	for i := range t.widths {
		t.widths[i] = width
	}
	t.bump()
}

func (t *Table) editCaption() *mygo.Signal[bool] {
	if t.captionOpen == nil {
		t.captionOpen = mygo.NewSignal(false)
	}
	return t.captionOpen
}

func (t *Table) hasCaption() bool {
	t.revision().Get()
	return t.Caption != "" || t.editCaption().Get()
}

func (t *Table) captionOffset() float32 {
	if t.hasCaption() {
		return tableCaptionHeight + tableCaptionGap
	}
	return 0
}

func (t *Table) captionView() {
	open := t.editCaption()
	mygo.Show(t.hasCaption, func() {
		// Put the grid's top inset above the caption. The column pins still
		// use the full inset, but a click on the title must reach its field.
		row := s.Of(s.Width(s.Fill), s.Height(tableCaptionHeight), s.MarginTop(tablePadTop), s.MarginBottom(-tablePadTop), s.ZIndex(1))
		mygo.Show(open, func() {
			value := mygo.NewSignal(t.Caption)
			finish := func(save bool) {
				if !open.Peek() {
					return
				}
				open.Set(false)
				if next := strings.TrimSpace(value.Peek()); save && next != t.Caption {
					t.checkpoint()
					t.Caption = next
					t.bump()
				}
			}
			field := mygo.TextInputBase(value).Placeholder(locale.EnterATableTitle()).OnSubmit(func() { finish(true) })
			field.Style(row, s.FixedLineHeight(tableCaptionHeight), s.TextAlign(s.Center), s.FontSize(13), s.Background(s.Transparent), s.BorderWidth(0), s.Padding(0)).Label(locale.TableTitle()).FocusRing(false).OnFocusLeave(func() { finish(true) }).OnPressOutside(func() { finish(true) })
			field.OnTextKey(func(k mygo.TextKey) bool {
				if k.Key == mygo.KeyEscape {
					finish(false)
					return true
				}
				return false
			})
			field.SetTextSelection(0, utf8.RuneCountInString(t.Caption)).AutoFocus()
		}, func() {
			btn := mygo.ButtonBase().Label(locale.EditTableTitle()).Style(row, s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorText))
			btn.Children(func() {
				mygo.Text(func() string { t.revision().Get(); return t.Caption }).Style(s.FontSize(13), s.FixedLineHeight(tableCaptionHeight), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
			t.ReadOnly.Lock(btn)
			btn.OnClick(func() { open.Set(true) })
		})
	})
}
