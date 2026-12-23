package database

import (
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (v View) clone() View {
	v.Hidden = slices.Clone(v.Hidden)
	v.Order = slices.Clone(v.Order)
	v.Sorts = slices.Clone(v.Sorts)
	v.Filters = slices.Clone(v.Filters)
	v.Groups = slices.Clone(v.Groups)
	v.Folded = maps.Clone(v.Folded)
	v.NoWrap = slices.Clone(v.NoWrap)
	v.Colors = slices.Clone(v.Colors)
	for i, c := range v.Colors {
		v.Colors[i].Additional = slices.Clone(c.Additional)
	}
	v.Widths = maps.Clone(v.Widths)
	return v
}

func (g *gridView) switchView(i int) {
	if i < 0 || i >= len(g.t.Views) {
		return
	}
	b := g.s
	b.active.Set(i)
	b.cursor.Set("")
	b.selection.Clear()
	b.cells.Set(mygo.ColumnRange{})
	b.picked.Clear()
	b.edit.Set(nil)
	b.detail.Set("")
	b.search.Set("")
	b.closeToolsExcept("")
	g.syncViewSignals()
}

type viewOperation struct {
	action string
	index  int
	name   string
}

func (g *gridView) viewPicker() {
	operation := mygo.NewSignal[*viewOperation](nil)
	ui.DialogFor(operation, func(op *viewOperation) (string, ui.DialogProps) {
		name := mygo.NewSignal(op.name)
		issue := mygo.NewSignal("")
		cancel := func() { operation.Set(nil) }
		remove := op.action == "deleteView"
		save := func() {
			if op.index < 0 || op.index >= len(g.t.Views) {
				cancel()
				return
			}
			title := strings.TrimSpace(name.Peek())
			if !remove {
				if title == "" {
					issue.Set(locale.EnterAViewName())
					return
				}
				for i, v := range g.t.Views {
					if (op.action != "renameView" || i != op.index) && strings.EqualFold(v.Name, title) {
						issue.Set(locale.AViewWithThatNameAlreadyExists())
						return
					}
				}
			}
			idx := op.index
			switch op.action {
			case "deleteView":
				if len(g.t.Views) == 1 {
					return
				}
				g.t.Views = slices.Delete(g.t.Views, idx, idx+1)
				idx = min(idx, len(g.t.Views)-1)
			case "renameView":
				g.t.Views[idx].Name = title
			default:
				var next View
				if op.action == "duplicateView" {
					next = g.t.Views[idx].clone()
				}
				next.Name = title
				g.t.Views = append(g.t.Views, next)
				idx = len(g.t.Views) - 1
			}
			g.switchView(idx)
			g.t.viewChanged()
			cancel()
		}
		return locale.Text(op.action), ui.DialogProps{Width: 360, Body: func() {
			if remove {
				mygo.Text(locale.RemoveView(op.name))
				return
			}
			ui.Field(name, ui.FieldProps{AriaLabel: locale.ViewName(), Placeholder: locale.ViewName()}).OnSubmit(save).AutoFocus()
			mygo.Show(func() bool { return issue.Get() != "" }, func() { mygo.Text(issue).Role(mygo.RoleAlert) })
		}, Footer: func() {
			ui.Button(locale.Cancel(), ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(cancel)
			if remove {
				ui.Button(locale.Delete(), ui.ButtonProps{Variant: ui.ButtonDestructive}).OnClick(save)
			} else {
				ui.Button(locale.Confirm()).OnClick(save)
			}
		}}
	})
	mygo.DynamicOn(func() string {
		g.t.viewVersion()
		if name := g.viewTracked().Name; name != "" {
			return name
		}
		return locale.AllItems()
	}, func(label string) {
		ui.MenuFunc(nil, label, func() []ui.MenuItem {
			active := g.activeIndex(false)
			items := make([]ui.MenuItem, 0, len(g.t.Views)+5)
			for i, v := range g.t.Views {
				items = append(items, ui.MenuItem{Label: v.Name, Kind: ui.MenuRadio, Checked: i == active, OnSelect: func() { g.switchView(i) }})
			}
			if g.props.ReadOnly.Active() {
				return items
			}
			items = append(items, ui.MenuItem{Kind: ui.MenuSeparator})
			for _, action := range []string{"newView", "duplicateView", "renameView", "deleteView"} {
				items = append(items, ui.MenuItem{Label: locale.Text(action), Disabled: action == "deleteView" && len(g.t.Views) == 1, Destructive: action == "deleteView", OnSelect: func() {
					name := label
					switch action {
					case "newView":
						name = locale.NumberedTable(len(g.t.Views) + 1)
					case "duplicateView":
						name = locale.NewCopy(name)
					}
					operation.Set(&viewOperation{action, active, name})
				}})
			}
			return items
		}, ui.MenuProps{AriaLabel: locale.SwitchView()}).Style(s.AlignSelf(s.Center), s.MaxWidth(172))
	})
}
