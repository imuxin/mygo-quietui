package database

import (
	"encoding/csv"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Quiet's add row is one hit target across the entire sheet, including the
// empty part after the last column. Its + shares the gutter's centre line.
func (g *gridView) appendLine(rows *mygo.Signal[computedRows]) {
	row := mygo.ButtonBase().Label(locale.AddARecord()).Key("sheet-append").Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Right(0),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorPointer), s.Radius(0, 0, 16, 16),
		s.Dynamic(func() s.Attr {
			colors := g.theme().Colors
			return s.Of(s.Background(s.Transparent), s.TextColor(theme.Color(colors.MutedForeground)),
				s.Hover(s.Background(theme.Color(colors.Accent)), s.TextColor(theme.Color(colors.Foreground))),
				s.FocusVisible(theme.FocusRingAttr(g.theme(), false)))
		}))
	row.Children(func() {
		mygo.Box().Style(s.Width(numberWidth), s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			icon.Glyph("plus", 15, s.Color{}).AccessHidden(true)
		})
		mygo.Show(func() bool { return rows.Get().count == 0 }, func() {
			mygo.Text(func() string {
				g.t.structVersion()
				if len(g.t.Records) > 0 {
					return locale.NoRecordsMatchTheFilter()
				}
				return locale.NoRecordsYet()
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
	row.OnClick(g.addRecord)
}

// The inline title is edited in place. Enter or blur accepts a non-empty
// name; Escape cancels. No global edit state leaks to a second mount.
func (g *gridView) inlineTitle() {
	renaming := mygo.NewSignal(false)
	row := mygo.Row().Group().Style(s.Align(s.Center), s.Height(28), s.Gap(6), s.MinWidth(0), s.MaxWidth(310))
	g.props.ReadOnly.Lock(row)
	row.Children(func() {
		icon.Glyph("kind-datatable", 16, s.Color{}).Style(s.AlignSelf(s.Center))
		mygo.Show(renaming, func() {
			name := mygo.NewSignal(g.title())
			finish := func() {
				if !renaming.Peek() {
					return
				}
				if value := strings.TrimSpace(name.Peek()); value != "" && value != g.t.Name {
					g.t.Name = value
					g.t.viewChanged()
				}
				renaming.Set(false)
			}
			in := ui.Field(name, ui.FieldProps{Size: ui.FieldSM, AriaLabel: locale.DatabaseName()}).OnSubmit(finish).OnTextKey(func(k mygo.TextKey) bool {
				if k.Key != mygo.KeyEscape {
					return false
				}
				renaming.Set(false)
				return true
			})
			in.Style(s.Width(160), s.Height(28)).OnFocusLeave(finish)
			mygo.Current().Post(func() {
				if in.Valid() {
					in.Focus()
					in.SetTextSelection(0, len([]rune(name.Peek())))
				}
			})
		}, func() {
			title := mygo.Text(func() string { g.t.viewVersion(); return g.title() }).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.MinWidth(0), s.Cursor(s.CursorText))
			title.OnPointer(func(e mygo.PointerEvent) {
				if e.Kind == mygo.PointerPress && e.Button == 0 && e.Clicks >= 2 {
					renaming.Set(true)
				}
			})
			ui.IconButton("pen-line", locale.RenameDatabase()).Style(s.Width(24), s.Height(24), s.AlignSelf(s.Center), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1))).OnClick(func() { renaming.Set(true) })
		})
	})
}

func (g *gridView) historyButtons() {
	for _, action := range []struct {
		name  string
		glyph icon.Name
		redo  bool
	}{{locale.Undo(), "undo", false}, {locale.Redo(), "redo", true}} {
		ui.IconButton(action.glyph, action.name, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, DisabledWhen: func() bool {
			g.t.dataVersion()
			if g.props.ReadOnly.Active() {
				return true
			}
			if action.redo {
				return len(g.t.history.future) == 0
			}
			return len(g.t.history.past) == 0
		}}).Style(s.AlignSelf(s.Center), s.Width(28), s.Height(28)).Tooltip(action.name).OnClick(func() {
			if action.redo {
				g.t.Redo()
			} else {
				g.t.Undo()
			}
			g.focusGrid()
		})
	}
	ui.Separator(ui.SeparatorProps{Vertical: true}).Style(s.Height(16), s.AlignSelf(s.Center), s.MarginX(3))
}
func (g *gridView) exportRows(markdown bool) string {
	fields := g.visibleFields()
	rows, _ := g.currentRows()
	var text strings.Builder
	writer := csv.NewWriter(&text)
	line := func(values []string) {
		if markdown {
			text.WriteString("| ")
			for i, v := range values {
				if i > 0 {
					text.WriteString(" | ")
				}
				text.WriteString(strings.NewReplacer("|", "\\|", "\n", "<br>").Replace(v))
			}
			text.WriteString(" |\n")
		} else {
			_ = writer.Write(values)
		}
	}
	headers := make([]string, len(fields))
	for i, f := range fields {
		headers[i] = f.label()
	}
	line(headers)
	if markdown {
		line(slices.Repeat([]string{"---"}, len(fields)))
	}
	for _, row := range rows {
		if row.record.ID == "" {
			continue
		}
		values := make([]string, len(fields))
		for i, f := range fields {
			values[i] = f.display(g.t.value(&row.record, f, nil))
		}
		line(values)
	}
	writer.Flush()
	return text.String()
}
func (g *gridView) moreButton() {
	ui.MenuFunc(nil, locale.MoreDatabaseActions(), func() []ui.MenuItem {
		return []ui.MenuItem{
			{Label: locale.ExportAsCSV(), Icon: "export", Disabled: g.props.ExportCSV == nil, OnSelect: func() {
				if g.props.ExportCSV != nil {
					g.props.ExportCSV(g.title(), []byte(g.exportRows(false)))
				}
			}},
			{Label: locale.CopyAsMarkdownTable(), Icon: "copy", OnSelect: func() { g.c.WriteClipboard(g.exportRows(true)); g.c.Toast(locale.Copied()) }},
		}
	}, ui.MenuProps{Icon: "ellipsis", IconOnly: true, AlignEnd: true}).Style(s.AlignSelf(s.Center), s.Width(28), s.Height(28))
}

func (g *gridView) batchActions() {
	st := g.s
	mygo.Show(func() bool {
		return st.cells.Get().All && st.selection.Len() > 0 && st.detail.Get() == "" && !g.props.ReadOnly.Active()
	}, func() {
		clear := func() { st.selection.Clear(); st.cursor.Set(""); st.cells.Set(mygo.ColumnRange{}) }
		ids := func() []string {
			var result []string
			for _, row := range g.rowsSig.Peek().items {
				if row.recordID != "" && st.selection.PeekHas(row.key) {
					result = append(result, row.recordID)
				}
			}
			return result
		}
		mygo.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(8), s.Justify(s.Center), s.ZIndex(5)).PassThrough(true).Children(func() {
			ui.Toolbar(func() {
				mygo.Text(func() string { return locale.SelectedRecords(st.selection.Len()) }).Style(s.FontSize(13), s.PaddingX(8), s.AlignSelf(s.Center))
				ui.Button(locale.Duplicate(), ui.ButtonProps{Icon: "copy", Variant: ui.ButtonGhost, Size: ui.SizeSM}).OnClick(func() {
					g.t.duplicateRecords(ids())
					clear()
				})
				ui.Button(locale.Delete(), ui.ButtonProps{Icon: "bin", Variant: ui.ButtonGhost, Size: ui.SizeSM}).Style(s.Dynamic(func() s.Attr {
					d := theme.Color(g.theme().Colors.Destructive)
					return s.Of(s.TextColor(d), s.Background(d.Alpha(.08)))
				})).OnClick(func() { g.t.RemoveRecords(ids()...); clear() })
				ui.Button(locale.Deselect(), ui.ButtonProps{Icon: "x", Variant: ui.ButtonGhost, Size: ui.SizeSM}).OnClick(clear)
			}).Style(s.Align(s.Center))
		})
	})
}
