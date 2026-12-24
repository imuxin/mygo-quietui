package ui_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
)

func guardTester(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) != 0 {
			t.Errorf("untracked reads: %v", u)
		}
		if w := tt.OwnedWrites(); len(w) != 0 {
			t.Errorf("owned writes: %v", w)
		}
		if se := tt.StaticEffects(); len(se) != 0 {
			t.Errorf("static effects: %v", se)
		}
		if sw := tt.StoreWrites(); len(sw) != 0 {
			t.Errorf("store writes: %v", sw)
		}
		if dm := tt.DisposedMemos(); len(dm) != 0 {
			t.Errorf("disposed memos: %v", dm)
		}
		tt.Close()
	})
}

func clickControl(t *testing.T, view *mygo.Tester, name string) {
	t.Helper()
	if err := view.Click(name); err != nil {
		t.Fatal(err)
	}
}

func controlAccess(t *testing.T, view *mygo.Tester, role mygo.AccessRole, name string) mygo.AccessInfo {
	t.Helper()
	n, ok := view.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing role %v named %q", role, name)
	}
	return n
}

func TestControlSwitchFrameClock(t *testing.T) {
	look := preset.Light().Clone()
	look.ID, look.Mode = "frame-clock", token.Dark
	look.Colors.Input, look.Colors.Primary = token.RGB(0, 0, 255), token.RGB(255, 0, 0)
	look.Colors.Background, look.Colors.Popover = token.RGB(0, 0, 0), token.RGB(255, 255, 255)
	on := mygo.NewSignal(false)
	var ctx *mygo.Context
	v := mygo.NewTesterWith(func() {
		ctx = mygo.Current()
		theme.Apply(look)
		mygo.Column().Style(s.Padding(10)).Children(func() {
			ui.Switch(on, "", ui.ControlProps{AriaLabel: "sync"})
		})
	}, 70, 40, mygo.TesterOptions{Now: time.Unix(100, 0)})
	guardTester(t, v)
	r := controlAccess(t, v, mygo.RoleSwitch, "sync").Bounds
	if r.W != 32 || math.Abs(float64(r.H)-18.4) > 1 {
		t.Fatalf("switch track bounds %+v", r)
	}
	// At the horizontal diameter the white thumb is distinguishable from the red/blue track.
	checkFrame := func(progress float64) {
		t.Helper()
		img := v.Image()
		y := int(r.Y + r.H/2)
		first, last := -1, -1
		for x := 0; x < 32; x++ {
			p := img.RGBAAt(int(r.X)+x, y)
			if p.G > 190 {
				if first == -1 {
					first = x
				}
				last = x
			}
		}
		center := float64(first+last+1) / 2
		if first < 0 || last-first < 13 || math.Abs(center-(9+14*progress)) > 1 {
			t.Fatalf("progress %.2f, thumb covers %d..%d, center %.1f", progress, first, last, center)
		}
		x := 4
		if progress < 0.5 {
			x = 27
		}
		p := img.RGBAAt(int(r.X)+x, y)
		want := s.RGB(0, 0, 255).MixOklab(s.RGB(255, 0, 0), float32(progress))
		if math.Abs(float64(p.R)-float64(want.R)) > 3 || math.Abs(float64(p.G)-float64(want.G)) > 3 || math.Abs(float64(p.B)-float64(want.B)) > 3 {
			t.Fatalf("progress %.2f, track pixel %+v, want ~%+v", progress, p, want)
		}
	}
	checkFrame(0)
	before := v.Stats()
	flipAt := ctx.Now()
	clickControl(t, v, "sync")
	if !on.Peek() || !controlAccess(t, v, mygo.RoleSwitch, "sync").Checked {
		t.Fatal("switch did not publish its new value immediately")
	}
	// Click advances the Tester clock by 16ms; advance to 75ms past flipAt.
	v.Advance(75*time.Millisecond - ctx.Now().Sub(flipAt) - 16*time.Millisecond)
	checkFrame(0.75)
	v.Advance(75*time.Millisecond - 16*time.Millisecond)
	checkFrame(1)
	after := v.Stats()
	if dMeasured, dArranged := after.Measured-before.Measured, after.Arranged-before.Arranged; dMeasured != 0 || dArranged != 0 {
		t.Fatalf("switch LivePose animation triggered layout: measured=%d arranged=%d, want 0", dMeasured, dArranged)
	}

	flipAt = ctx.Now()
	v.Key(0, mygo.KeySpace)
	v.Advance(75*time.Millisecond - ctx.Now().Sub(flipAt) - 16*time.Millisecond)
	checkFrame(0.25)
	v.Advance(75*time.Millisecond - 16*time.Millisecond)
	checkFrame(0)

	v.SetPreferences(mygo.Preferences{ReduceMotion: true})
	clickControl(t, v, "sync")
	checkFrame(1)
}

func TestControlPointerKeyboardAndSelection(t *testing.T) {
	checked := mygo.NewSignal(false)
	bold := mygo.NewSignal(false)
	choseType := false
	radio := mygo.NewSignal(0)
	view := mygo.NewSignal(0)
	swatch := mygo.NewSignal(0)
	clicks, checkChanges := 0, 0
	mixed := mygo.NewSignal(mygo.CheckMixed)
	v := mygo.NewTester(func() {
		mygo.Column().Style(s.Padding(8), s.Gap(6)).Children(func() {
			ui.IconButton("plus", "Add item").OnClick(func() {
				clicks++
			})
			ui.Checkbox(checked, "Include images").OnChange(func() {
				checkChanges++
			})
			ui.CheckboxState(mixed, "All media")
			ui.RadioGroup("Scope", func() {
				ui.Radio(radio, 0, "Page")
				ui.Radio(radio, 1, "Folder")
			}).Style(s.Direction(s.Horizontal))
			ui.Segmented(view, []ui.Segment{
				{Icon: "view-grid", AriaLabel: "Grid"},
				{Label: "Hidden", Disabled: true},
				{Label: "List"},
			}, ui.ControlProps{AriaLabel: "View"})
			ui.RadioGroup("Color", func() {
				ui.Swatch(swatch, 0, s.RGB(0, 0, 20), "Navy")
				ui.Swatch(swatch, 1, s.RGB(0, 100, 0), "Green")
			}).Style(s.Direction(s.Horizontal))
			ui.Toolbar(func() {
				ui.ToggleGroup("Style", func() { ui.Toggle(bold, "", ui.ToggleProps{Icon: "bold", AriaLabel: "Bold"}) })
				ui.ButtonGroupSeparator()
				ui.BlockHandle("type", "Paragraph").Menu(func(menu *mygo.Menu) {
					menu.Item("Heading").OnClick(func() {
						choseType = true
					})
				})
			}).Label("Format")
		})
	}, 460, 380)
	guardTester(t, v)
	ic := controlAccess(t, v, mygo.RoleButton, "Add item")
	if ic.Bounds.W != 28 || ic.Bounds.H != 28 {
		t.Fatalf("icon button size %+v", ic.Bounds)
	}
	clickControl(t, v, "Add item")
	v.Key(0, mygo.KeyEnter)
	if clicks != 2 {
		t.Fatalf("pointer and Enter produced %d activations", clicks)
	}
	r := controlAccess(t, v, mygo.RoleCheckBox, "Include images").Bounds
	v.ClickAt(mygo.Point{X: r.X + r.W - 3, Y: r.Y + r.H/2})
	if !checked.Peek() || checkChanges != 1 {
		t.Fatal("clicking checkbox text did not toggle it exactly once")
	}
	if !controlAccess(t, v, mygo.RoleCheckBox, "All media").Mixed {
		t.Fatal("mixed state is missing")
	}
	clickControl(t, v, "All media")
	if mixed.Peek() != mygo.CheckOn {
		t.Fatalf("mixed checkbox became %v", mixed.Peek())
	}
	clickControl(t, v, "Page")
	v.Key(0, mygo.KeyRight)
	if radio.Peek() != 1 || !controlAccess(t, v, mygo.RoleRadio, "Folder").Checked {
		t.Fatal("radio group did not follow Right")
	}
	clickControl(t, v, "Grid")
	v.Key(0, mygo.KeyRight)
	if view.Peek() != 2 || !v.Focused("List") || !controlAccess(t, v, mygo.RoleRadio, "List").Segment {
		t.Fatal("segment arrows did not skip the disabled segment")
	}
	green := controlAccess(t, v, mygo.RoleRadio, "Green")
	borderPx := func() color.RGBA {
		return v.Image().RGBAAt(int(green.Bounds.X+green.Bounds.W/2), int(green.Bounds.Y))
	}
	idleBorder := borderPx()
	v.MoveTo(mygo.Point{X: green.Bounds.X + green.Bounds.W/2, Y: green.Bounds.Y + green.Bounds.H/2})
	v.Frame()
	if hoverBorder := borderPx(); hoverBorder == idleBorder {
		t.Fatalf("unselected swatch hover did not change border pixel: %v", hoverBorder)
	}
	clickControl(t, v, "Green")
	if swatch.Peek() != 1 || !controlAccess(t, v, mygo.RoleRadio, "Green").Checked {
		t.Fatal("swatch did not select")
	}
	clickControl(t, v, "Bold")
	if !bold.Peek() || !controlAccess(t, v, mygo.RoleToggleButton, "Bold").Checked {
		t.Fatal("toggle did not expose pressed state")
	}
	v.Key(0, mygo.KeyRight)
	if !v.Focused("Paragraph") {
		t.Fatal("toolbar did not move keyboard focus to the block handle")
	}
	if b := controlAccess(t, v, mygo.RoleMenuButton, "Paragraph"); b.Bounds.W != 42 || b.Bounds.H != 26 || b.HasPopup != mygo.PopupMenu {
		t.Fatalf("block handle %+v", b)
	}
	v.Key(0, mygo.KeyEnter)
	if err := v.ChooseMenuItem("Heading"); err != nil || !choseType {
		t.Fatalf("block menu selection %v, error %v", choseType, err)
	}
}

func TestChoiceRowKeyboardFocusWithExternalHighlight(t *testing.T) {
	active := mygo.NewSignal(true)
	v := mygo.NewTester(func() {
		theme.Apply(preset.Light())
		mygo.Column().Role(mygo.RoleListBox).Style(s.Width(180), s.Padding(8)).Children(func() {
			ui.ChoiceRow(ui.ChoiceRowProps{Label: "Option", ActiveWhen: active.Get})
		})
	}, 200, 64)
	guardTester(t, v)
	r := controlAccess(t, v, mygo.RoleListItem, "Option").Bounds
	fill := func() color.RGBA { return v.Image().RGBAAt(int(r.X+r.W-12), int(r.Y+r.H/2)) }
	highlight := fill()
	active.Set(false)
	v.Frame()
	if fill() == highlight {
		t.Fatal("external highlight did not clear")
	}
	v.Key(0, mygo.KeyTab)
	if !v.Focused("Option") || fill() != highlight {
		t.Fatal("keyboard focus must highlight the row even when ActiveWhen is false")
	}
}

func TestControlFieldsSelectAndSlider(t *testing.T) {
	title := mygo.NewSignal("")
	note := mygo.NewSignal("")
	changes := 0
	choice := mygo.NewSignal("Private")
	opacity := mygo.NewSignal(25.0)
	v := mygo.NewTester(func() {
		mygo.Column().Style(s.Padding(10), s.Width(270), s.Gap(8)).Children(func() {
			label := ui.Label("Name")
			ui.Field(title, ui.FieldProps{
				Placeholder: "Add a title",
				InvalidWhen: func() bool { return title.Get() == "" },
			}).LabelledBy(label)
			ui.Textarea(note, ui.FieldProps{AriaLabel: "Summary"})
			ui.Select(choice, []string{"Private", "Team", "Public"}, ui.FieldProps{
				Size:      ui.FieldSM,
				AriaLabel: "Visibility",
			}).OnChange(func() { changes++ })
			ui.Slider(opacity, 0, 100, ui.SliderProps{AriaLabel: "Opacity", Step: 5}).Style(s.Width(216))
		})
	}, 340, 340)
	guardTester(t, v)
	if f := controlAccess(t, v, mygo.RoleTextField, "Name"); !f.Invalid || f.Placeholder != "Add a title" {
		t.Fatalf("initial field %+v", f)
	}
	v.Key(0, mygo.KeyTab)
	v.Type("读书")
	if title.Peek() != "读书" || controlAccess(t, v, mygo.RoleTextField, "Name").Invalid {
		t.Fatalf("typed title %q", title.Peek())
	}
	clickControl(t, v, "Summary")
	v.Type("one")
	v.Key(0, mygo.KeyEnter)
	v.Type("two")
	if note.Peek() != "one\ntwo" || !controlAccess(t, v, mygo.RoleTextField, "Summary").Multiline {
		t.Fatalf("multiline input %q", note.Peek())
	}
	clickControl(t, v, "Visibility")
	controlAccess(t, v, mygo.RoleListItem, "Team")
	v.Key(0, mygo.KeyEnd)
	v.Key(0, mygo.KeyEnter)
	if choice.Peek() != "Public" || changes != 1 {
		t.Fatalf("select chose %q and reported %d changes", choice.Peek(), changes)
	}
	clickControl(t, v, "Visibility")
	clickControl(t, v, "Team")
	if choice.Peek() != "Team" || changes != 2 {
		t.Fatalf("pointer chose %q, changes %d", choice.Peek(), changes)
	}
	r := controlAccess(t, v, mygo.RoleSlider, "Opacity").Bounds
	y := r.Y + r.H/2
	v.Press(mygo.Point{X: r.X + 8, Y: y}, 0)
	v.MoveTo(mygo.Point{X: r.X + 158, Y: y})
	if opacity.Peek() != 75 {
		t.Fatalf("drag set opacity to %v", opacity.Peek())
	}
	v.Release(mygo.Point{X: r.X + 158, Y: y})
	v.Key(0, mygo.KeyEnd)
	v.Key(0, mygo.KeyLeft)
	if n := controlAccess(t, v, mygo.RoleSlider, "Opacity"); opacity.Peek() != 95 || n.Now != 95 || n.Step != 5 {
		t.Fatalf("keyboard opacity %v, accessible range %+v", opacity.Peek(), n)
	}
}

func TestControlThemesHoverPressAndFocus(t *testing.T) {
	custom := preset.Light().Clone()
	custom.Colors.Primary, custom.Colors.PrimaryHover = token.RGB(40, 75, 160), token.RGB(65, 95, 180)
	custom.Geo.ControlHeight = 44
	dark := preset.Dark().Clone()
	dark.ID, dark.Mode = "raised-paper", token.Light
	v := mygo.NewTester(func() {
		theme.Apply(preset.Light())
		mygo.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			theme.Scoped(custom).Children(func() { ui.Button("Save").Style(s.Width(92)) })
			theme.Scoped(dark).Children(func() {
				ui.Card(func() {
					ui.Button("Raised", ui.ButtonProps{Variant: ui.ButtonGhost, Selected: true}).Style(s.Width(92))
				}).Style(s.Width(125))
				ui.Button("Page", ui.ButtonProps{Variant: ui.ButtonGhost, Selected: true}).Style(s.Width(92))
			})
		})
	}, 210, 210)
	guardTester(t, v)
	pixel := func(x, y float32) color.RGBA { return v.Image().RGBAAt(int(x), int(y)) }
	wantColor := func(actual color.RGBA, want s.Color) {
		t.Helper()
		if math.Abs(float64(actual.R)-float64(want.R)) > 2 || math.Abs(float64(actual.G)-float64(want.G)) > 2 || math.Abs(float64(actual.B)-float64(want.B)) > 2 {
			t.Fatalf("actual pixel %v, want %v", actual, want)
		}
	}
	r := controlAccess(t, v, mygo.RoleButton, "Save").Bounds
	if r.H != 44 {
		t.Fatalf("custom height %v", r.H)
	}
	sample := func() color.RGBA { return pixel(r.X+12, r.Y+r.H/2) }
	wantColor(sample(), theme.Color(custom.Colors.Primary))
	v.MoveTo(mygo.Point{X: r.X + 12, Y: r.Y + r.H/2})
	wantColor(sample(), theme.Color(custom.Colors.PrimaryHover))
	v.Press(mygo.Point{X: r.X + 12, Y: r.Y + r.H/2}, 0)
	if pressed := controlAccess(t, v, mygo.RoleButton, "Save").Bounds; pressed.Y != r.Y+1 {
		t.Fatalf("pressed y %v, rest %v", pressed.Y, r.Y)
	}
	v.Release(mygo.Point{X: r.X + 12, Y: r.Y + r.H/2})
	for _, tc := range []struct {
		name string
		fill token.Color
	}{{"Raised", dark.Colors.Accent}, {"Page", dark.Colors.Muted}} {
		b := controlAccess(t, v, mygo.RoleToggleButton, tc.name)
		if !b.Checked {
			t.Fatalf("%s is not announced as selected", tc.name)
		}
		wantColor(pixel(b.Bounds.X+12, b.Bounds.Y+b.Bounds.H/2), theme.Color(tc.fill))
	}
	v.Key(0, mygo.KeyTab)
	if !v.Focused("Raised") {
		t.Fatal("keyboard focus did not enter the card")
	}
}

func TestCustomControlStateColors(t *testing.T) {
	skin := preset.Light().Clone()
	skin.ID, skin.Name, skin.Group, skin.Mode = "studio", "Studio", "local", token.Dark
	c := &skin.Colors
	c.Outline, c.OutlineBorder, c.OutlineHover = token.MustHex("#447799"), token.MustHex("#225533"), token.MustHex("#aa6677")
	c.GhostHover, c.ToggleOutline = token.MustHex("#88aa33"), token.MustHex("#664488")
	c.DestructiveHover, c.SegmentSelected = token.MustHex("#993344"), token.MustHex("#3366aa")
	skin.Geo.SegmentBorderWidth = 3
	on := mygo.NewSignal(false)
	selected := mygo.NewSignal(0)
	v := mygo.NewTester(func() {
		theme.Apply(skin)
		mygo.Column().Style(s.Padding(8), s.Gap(5)).Children(func() {
			ui.Button("", ui.ButtonProps{Variant: ui.ButtonOutline, AriaLabel: "Outline"})
			ui.Button("", ui.ButtonProps{Variant: ui.ButtonDestructive, AriaLabel: "Delete"})
			ui.Button("", ui.ButtonProps{Variant: ui.ButtonGhost, AriaLabel: "Ghost"})
			ui.Toggle(on, "", ui.ToggleProps{Outline: true, AriaLabel: "Toggle"})
			ui.BlockHandle("type", "Handle")
			ui.Segmented(selected, []ui.Segment{{AriaLabel: "Selected"}})
		})
	}, 180, 285)
	guardTester(t, v)
	for _, tc := range []struct {
		name  string
		hover bool
		x     float32
		want  token.Color
	}{
		{"Outline", false, 5, c.Outline}, {"Outline", false, 0, c.OutlineBorder},
		{"Outline", true, 5, c.OutlineHover}, {"Delete", true, 5, c.DestructiveHover},
		{"Ghost", true, 5, c.GhostHover}, {"Toggle", false, 5, c.ToggleOutline},
		{"Handle", false, 5, c.Outline}, {"Selected", false, 5, c.SegmentSelected}, {"Selected", false, 1, c.Input},
	} {
		n, ok := v.AccessNamed(tc.name)
		if !ok {
			t.Fatalf("missing native control %q", tc.name)
		}
		x, y := n.Bounds.X+tc.x, n.Bounds.Y+n.Bounds.H/2
		if tc.hover {
			v.MoveTo(mygo.Point{X: x, Y: y})
		}
		r, g, b, a := tc.want.ToSRGB()
		if got := v.Image().RGBAAt(int(x), int(y)); got != (color.RGBA{r, g, b, a}) {
			t.Errorf("%s hover=%v at x+%g: got %v, want %s", tc.name, tc.hover, tc.x, got, tc.want.HexString())
		}
	}
}

func TestControlNilBindingsAndCallbacks(t *testing.T) {
	v := mygo.NewTester(func() {
		mygo.Column().Style(s.Padding(8), s.Gap(4)).Children(func() {
			ui.Checkbox(nil, "check")
			ui.CheckboxState(nil, "tristate")
			ui.Switch(nil, "switch")
			ui.Radio[int](nil, 1, "radio")
			ui.Field(nil, ui.FieldProps{AriaLabel: "input"})
			ui.Textarea(nil, ui.FieldProps{AriaLabel: "area"})
			ui.Select(nil, []string{"value"}, ui.FieldProps{AriaLabel: "select"})
			ui.Segmented(nil, []ui.Segment{{Label: "a"}}, ui.ControlProps{AriaLabel: "segments"})
			ui.Swatch[int](nil, 1, s.RGB(1, 2, 3), "swatch")
			ui.Slider(nil, 0, 10, ui.SliderProps{AriaLabel: "slider"})
			ui.Toggle(nil, "toggle")
			ui.RadioGroup("empty", nil)
			ui.Toolbar(nil)
			ui.Card(nil)
			ui.Button("next")
		})
	}, 300, 540)
	guardTester(t, v)
	for _, n := range []string{"check", "tristate", "switch", "radio", "input", "area", "select", "segments", "swatch", "slider", "toggle"} {
		if a, ok := v.AccessNamed(n); !ok || !a.Disabled {
			t.Fatalf("nil %s was not exposed as disabled: %+v", n, a)
		}
	}
	v.Key(0, mygo.KeyTab)
	if !v.Focused("next") {
		t.Fatal("nil bindings accepted keyboard focus")
	}
}

func TestButtonFollowsThemeStyle(t *testing.T) {
	raised := preset.Light().Clone()
	raised.Style = token.Classic
	raised.Geo.ControlHeight = 40
	raised.Material = token.Material{PressScale: .97}
	v := mygo.NewTester(func() {
		mygo.Column().Style(s.Padding(12), s.Gap(12)).Children(func() {
			theme.Scoped(raised).Children(func() { ui.Button("Classic").Style(s.Width(92)) })
			theme.Scoped(preset.Light()).Children(func() { ui.Button("Clean").Style(s.Width(92)) })
		})
	}, 140, 140)
	guardTester(t, v)
	// Sample the face's left margin, between the edge and the label.
	shade := func(r mygo.Rect, y float32) color.RGBA { return v.Image().RGBAAt(int(r.X+8), int(r.Y+y)) }
	classic, clean := controlAccess(t, v, mygo.RoleButton, "Classic").Bounds, controlAccess(t, v, mygo.RoleButton, "Clean").Bounds
	if classic.H != raised.Geo.ControlHeight || clean.H != preset.Light().Geo.ControlHeight {
		t.Fatalf("heights %v and %v do not follow the styles", classic.H, clean.H)
	}
	if top, bottom := shade(classic, 4), shade(classic, classic.H-4); top.R <= bottom.R {
		t.Fatalf("Classic primary is not graded lighter at the top: %v over %v", top, bottom)
	}
	if top, bottom := shade(clean, 4), shade(clean, clean.H-4); top != bottom {
		t.Fatalf("Clean primary is not flat: %v over %v", top, bottom)
	}
	at := func(r mygo.Rect) mygo.Point { return mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }
	v.Press(at(classic), 0)
	if pressed := controlAccess(t, v, mygo.RoleButton, "Classic").Bounds; pressed.W >= classic.W || pressed.Y <= classic.Y {
		t.Fatalf("Classic press did not shrink around the center: %+v from %+v", pressed, classic)
	}
	v.Release(at(classic))
	v.Press(at(clean), 0)
	if pressed := controlAccess(t, v, mygo.RoleButton, "Clean").Bounds; pressed.W != clean.W || pressed.Y != clean.Y+1 {
		t.Fatalf("Clean press did not nudge down: %+v from %+v", pressed, clean)
	}
}

func TestControlsZeroBindingHoverAndButtonGroupRadius(t *testing.T) {
	on := mygo.NewSignal(false)
	seg := mygo.NewSignal(0)
	sel := mygo.NewSignal("Alpha")
	look := mygo.NewSignal(preset.Light().Clone())
	v := mygo.NewTester(func() {
		theme.ScopedFunc(look.Get, func() {
			mygo.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				ui.Button("Action")
				ui.Toggle(on, "Pin")
				ui.Segmented(seg, []ui.Segment{{Label: "One"}, {Label: "Two"}})
				ui.Select(sel, []string{"Alpha", "Beta"}, ui.FieldProps{AriaLabel: "Choice"})
				ui.ButtonGroup(func() {
					ui.Button("Left", ui.ButtonProps{Variant: ui.ButtonOutline})
					ui.Button("Right", ui.ButtonProps{Variant: ui.ButtonOutline})
				})
			})
		})
	}, 240, 260)
	guardTester(t, v)

	btn := controlAccess(t, v, mygo.RoleButton, "Action").Bounds
	tog := controlAccess(t, v, mygo.RoleToggleButton, "Pin").Bounds
	two := controlAccess(t, v, mygo.RoleRadio, "Two").Bounds
	chNode, ok := v.AccessNamed("Choice")
	if !ok {
		t.Fatal("missing Choice select")
	}
	ch := chNode.Bounds
	center := func(r mygo.Rect) mygo.Point { return mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

	before := v.Stats()
	for _, pt := range []mygo.Point{center(btn), center(tog), center(two), center(ch), {X: 2, Y: 2}} {
		v.MoveTo(pt)
	}
	after := v.Stats()
	if dBind, dMade, dArr := after.Bindings-before.Bindings, after.Made-before.Made, after.Arranged-before.Arranged; dBind != 0 || dMade != 0 || dArr != 0 {
		t.Fatalf("hovering zero-binding controls ran bindings=%d made=%d arranged=%d, want 0", dBind, dMade, dArr)
	}

	before = v.Stats()
	next := look.Peek().Clone()
	next.Geo.ControlRadius = 18
	look.Set(next)
	v.Frame()
	after = v.Stats()
	if dMade := after.Made - before.Made; dMade != 0 {
		t.Fatalf("updating theme radius rebuilt %d nodes, want 0", dMade)
	}
}
