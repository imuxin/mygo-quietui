package ui_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
)

func clickControl(t *testing.T, view *mygo.Tester, name string) {
	t.Helper()
	if err := view.Click(name); err != nil {
		t.Fatal(err)
	}
}

func controlAccess(t *testing.T, view *mygo.Tester, role mygo.Role, name string) mygo.AccessInfo {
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
	var on bool
	v := mygo.NewTesterWith(func(c *mygo.Context) {
		theme.Apply(c, look)
		mygo.Column(c).Padding(10).Children(func() { ui.Switch(c, &on, "", ui.ControlProps{AriaLabel: "sync"}) })
	}, 70, 40, mygo.TesterOptions{Now: time.Unix(100, 0)})
	r := controlAccess(t, v, mygo.RoleSwitch, "sync").Bounds
	if r.W != 32 || math.Abs(float64(r.H)-18.4) > 1 {
		t.Fatalf("switch track bounds %+v", r)
	}
	// At the horizontal diameter the white thumb is distinguishable from the red/blue track.
	checkFrame := func(progress float64) {
		t.Helper()
		v.Frame()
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
		if math.Abs(float64(p.R)-255*progress) > 3 || math.Abs(float64(p.B)-255*(1-progress)) > 3 {
			t.Fatalf("progress %.2f, track pixel %+v", progress, p)
		}
	}
	checkFrame(0)
	clickControl(t, v, "sync")
	if !on || !controlAccess(t, v, mygo.RoleSwitch, "sync").Checked {
		t.Fatal("switch did not publish its new value immediately")
	}
	checkFrame(0)
	v.Advance(75 * time.Millisecond)
	checkFrame(0.75)
	v.Advance(75 * time.Millisecond)
	checkFrame(1)
	v.Key(0, mygo.KeySpace)
	v.Advance(75 * time.Millisecond)
	checkFrame(0.25)
	v.Advance(75 * time.Millisecond)
	checkFrame(0)
	v.SetPreferences(mygo.Preferences{ReduceMotion: true})
	clickControl(t, v, "sync")
	checkFrame(1)
}

func TestControlPointerKeyboardAndSelection(t *testing.T) {
	var checked, bold, choseType bool
	var radio, view, swatch, clicks, checkChanges int
	mixed := mygo.CheckMixed
	v := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).Padding(8).Gap(6).Children(func() {
			if ui.IconButton(c, "plus", "Add item").Clicked() {
				clicks++
			}
			if ui.Checkbox(c, &checked, "Include images").Changed() {
				checkChanges++
			}
			ui.CheckboxState(c, &mixed, "All media")
			ui.RadioGroup(c, "Scope", func() {
				ui.Radio(c, &radio, 0, "Page")
				ui.Radio(c, &radio, 1, "Folder")
			}).Row()
			ui.Segmented(c, &view, []ui.Segment{{Icon: "view-grid", AriaLabel: "Grid"}, {Label: "Hidden", Disabled: true}, {Label: "List"}}, ui.ControlProps{AriaLabel: "View"})
			ui.RadioGroup(c, "Color", func() {
				ui.Swatch(c, &swatch, 0, mygo.RGB(0, 0, 20), "Navy")
				ui.Swatch(c, &swatch, 1, mygo.RGB(0, 100, 0), "Green")
			}).Row()
			ui.Toolbar(c, func() {
				ui.ToggleGroup(c, "Style", func() { ui.Toggle(c, &bold, "", ui.ToggleProps{Icon: "bold", AriaLabel: "Bold"}) })
				ui.ButtonGroupSeparator(c)
				ui.BlockHandle(c, "type", "Paragraph").Menu(func(menu *mygo.Menu) {
					if menu.Item("Heading").Chosen() {
						choseType = true
					}
				})
			}).Label("Format")
		})
	}, 460, 380)
	icon := controlAccess(t, v, mygo.RoleButton, "Add item")
	if icon.Bounds.W != 28 || icon.Bounds.H != 28 {
		t.Fatalf("icon button size %+v", icon.Bounds)
	}
	clickControl(t, v, "Add item")
	v.Key(0, mygo.KeyEnter)
	if clicks != 2 {
		t.Fatalf("pointer and Enter produced %d activations", clicks)
	}
	r := controlAccess(t, v, mygo.RoleCheckBox, "Include images").Bounds
	v.ClickAt(r.X+r.W-3, r.Y+r.H/2)
	if !checked || checkChanges != 1 {
		t.Fatal("clicking checkbox text did not toggle it exactly once")
	}
	if !controlAccess(t, v, mygo.RoleCheckBox, "All media").Mixed {
		t.Fatal("mixed state is missing")
	}
	clickControl(t, v, "All media")
	if mixed != mygo.CheckOn {
		t.Fatalf("mixed checkbox became %v", mixed)
	}
	clickControl(t, v, "Page")
	v.Key(0, mygo.KeyRight)
	if radio != 1 || !controlAccess(t, v, mygo.RoleRadio, "Folder").Checked {
		t.Fatal("radio group did not follow Right")
	}
	clickControl(t, v, "Grid")
	v.Key(0, mygo.KeyRight)
	if view != 2 || !v.Focused("List") || !controlAccess(t, v, mygo.RoleRadio, "List").Segment {
		t.Fatal("segment arrows did not skip the disabled segment")
	}
	clickControl(t, v, "Green")
	if swatch != 1 || !controlAccess(t, v, mygo.RoleRadio, "Green").Checked {
		t.Fatal("swatch did not select")
	}
	clickControl(t, v, "Bold")
	if !bold || !controlAccess(t, v, mygo.RoleToggleButton, "Bold").Checked {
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

func TestControlFieldsSelectAndSlider(t *testing.T) {
	var title, note string
	var changes int
	choice, opacity := "Private", 25.0
	v := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).Padding(10).Width(270).Gap(8).Children(func() {
			label := ui.Label(c, "Name")
			ui.Field(c, &title, ui.FieldProps{Placeholder: "Add a title", Invalid: title == ""}).LabelledBy(label)
			ui.Textarea(c, &note, ui.FieldProps{AriaLabel: "Summary"})
			if ui.Select(c, &choice, []string{"Private", "Team", "Public"}, ui.FieldProps{Size: ui.FieldSM, AriaLabel: "Visibility"}).Changed() {
				changes++
			}
			ui.Slider(c, &opacity, 0, 100, ui.SliderProps{AriaLabel: "Opacity", Step: 5}).Width(216)
		})
	}, 340, 340)
	if f := controlAccess(t, v, mygo.RoleTextField, "Name"); !f.Invalid || f.Placeholder != "Add a title" {
		t.Fatalf("initial field %+v", f)
	}
	v.Key(0, mygo.KeyTab)
	v.Type("读书")
	if title != "读书" || controlAccess(t, v, mygo.RoleTextField, "Name").Invalid {
		t.Fatalf("typed title %q", title)
	}
	clickControl(t, v, "Summary")
	v.Type("one")
	v.Key(0, mygo.KeyEnter)
	v.Type("two")
	if note != "one\ntwo" || !controlAccess(t, v, mygo.RoleTextField, "Summary").Multiline {
		t.Fatalf("multiline input %q", note)
	}
	clickControl(t, v, "Visibility")
	controlAccess(t, v, mygo.RoleOption, "Team")
	v.Key(0, mygo.KeyEnd)
	v.Key(0, mygo.KeyEnter)
	if choice != "Public" || changes != 1 {
		t.Fatalf("select chose %q and reported %d changes", choice, changes)
	}
	clickControl(t, v, "Visibility")
	clickControl(t, v, "Team")
	if choice != "Team" || changes != 2 {
		t.Fatalf("pointer chose %q, changes %d", choice, changes)
	}
	r := controlAccess(t, v, mygo.RoleSlider, "Opacity").Bounds
	y := r.Y + r.H/2
	v.Press(r.X+8, y)
	v.Move(r.X+158, y)
	if opacity != 75 {
		t.Fatalf("drag set opacity to %v", opacity)
	}
	v.Release(r.X+158, y)
	v.Key(0, mygo.KeyEnd)
	v.Key(0, mygo.KeyLeft)
	if n := controlAccess(t, v, mygo.RoleSlider, "Opacity"); opacity != 95 || n.Now != 95 || n.Step != 5 {
		t.Fatalf("keyboard opacity %v, accessible range %+v", opacity, n)
	}
}

func TestControlThemesHoverPressAndFocus(t *testing.T) {
	custom := preset.Light().Clone()
	custom.Colors.Primary, custom.Colors.PrimaryHover = token.RGB(40, 75, 160), token.RGB(65, 95, 180)
	custom.Geo.ControlHeight = 44
	dark := preset.Dark().Clone()
	dark.ID, dark.Mode = "raised-paper", token.Light
	v := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, preset.Light())
		mygo.Column(c).Padding(12).Gap(12).Children(func() {
			theme.Scoped(c, custom).Children(func() { ui.Button(c, "Save").Width(92) })
			theme.Scoped(c, dark).Children(func() {
				ui.Card(c, func() { ui.Button(c, "Raised", ui.ButtonProps{Variant: ui.ButtonGhost, Selected: true}).Width(92) }).Width(125)
				ui.Button(c, "Page", ui.ButtonProps{Variant: ui.ButtonGhost, Selected: true}).Width(92)
			})
		})
	}, 210, 210)
	pixel := func(x, y float32) color.RGBA { return v.Image().RGBAAt(int(x), int(y)) }
	wantColor := func(actual color.RGBA, want mygo.Color) {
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
	v.Move(r.X+12, r.Y+r.H/2)
	wantColor(sample(), theme.Color(custom.Colors.PrimaryHover))
	v.Press(r.X+12, r.Y+r.H/2)
	if pressed := controlAccess(t, v, mygo.RoleButton, "Save").Bounds; pressed.Y != r.Y+1 {
		t.Fatalf("pressed y %v, rest %v", pressed.Y, r.Y)
	}
	v.Release(r.X+12, r.Y+r.H/2)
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
	var on bool
	var selected int
	v := mygo.NewTester(func(ctx *mygo.Context) {
		theme.Apply(ctx, skin)
		mygo.Column(ctx).Padding(8).Gap(5).Children(func() {
			ui.Button(ctx, "", ui.ButtonProps{Variant: ui.ButtonOutline, AriaLabel: "Outline"})
			ui.Button(ctx, "", ui.ButtonProps{Variant: ui.ButtonDestructive, AriaLabel: "Delete"})
			ui.Button(ctx, "", ui.ButtonProps{Variant: ui.ButtonGhost, AriaLabel: "Ghost"})
			ui.Toggle(ctx, &on, "", ui.ToggleProps{Outline: true, AriaLabel: "Toggle"})
			ui.BlockHandle(ctx, "type", "Handle")
			ui.Segmented(ctx, &selected, []ui.Segment{{AriaLabel: "Selected"}})
		})
	}, 180, 285)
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
		n, ok := v.Access(tc.name)
		if !ok {
			t.Fatalf("missing native control %q", tc.name)
		}
		x, y := n.Bounds.X+tc.x, n.Bounds.Y+n.Bounds.H/2
		if tc.hover {
			v.Move(x, y)
		}
		r, g, b, a := tc.want.ToSRGB()
		if got := v.Image().RGBAAt(int(x), int(y)); got != (color.RGBA{r, g, b, a}) {
			t.Errorf("%s hover=%v at x+%g: got %v, want %s", tc.name, tc.hover, tc.x, got, tc.want.HexString())
		}
	}
}

func TestControlNilBindingsAndCallbacks(t *testing.T) {
	// A missing context produces absent MyGO elements, including for composed containers.
	for _, el := range []mygo.Element{ui.Button(nil, "x"), ui.Field(nil, nil), ui.Switch(nil, nil, "x"), ui.Toolbar(nil, nil), ui.Card(nil, nil), ui.Slider(nil, nil, 0, 1)} {
		if el.Valid() {
			t.Fatal("control returned a live element without a frame")
		}
	}
	v := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).Padding(8).Gap(4).Children(func() {
			ui.Checkbox(c, nil, "check")
			ui.CheckboxState(c, nil, "tristate")
			ui.Switch(c, nil, "switch")
			ui.Radio(c, nil, 1, "radio")
			ui.Field(c, nil, ui.FieldProps{AriaLabel: "input"})
			ui.Textarea(c, nil, ui.FieldProps{AriaLabel: "area"})
			ui.Select(c, nil, []string{"value"}, ui.FieldProps{AriaLabel: "select"})
			ui.Segmented(c, nil, []ui.Segment{{Label: "a"}}, ui.ControlProps{AriaLabel: "segments"})
			ui.Swatch(c, nil, 1, mygo.RGB(1, 2, 3), "swatch")
			ui.Slider(c, nil, 0, 10, ui.SliderProps{AriaLabel: "slider"})
			ui.Toggle(c, nil, "toggle")
			ui.RadioGroup(c, "empty", nil)
			ui.Toolbar(c, nil)
			ui.Card(c, nil)
			ui.Button(c, "next")
		})
	}, 300, 540)
	for _, n := range []string{"check", "tristate", "switch", "radio", "input", "area", "select", "segments", "swatch", "slider", "toggle"} {
		if a, ok := v.Access(n); !ok || !a.Disabled {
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
	v := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).Padding(12).Gap(12).Children(func() {
			theme.Scoped(c, raised).Children(func() { ui.Button(c, "Classic").Width(92) })
			theme.Scoped(c, preset.Light()).Children(func() { ui.Button(c, "Clean").Width(92) })
		})
	}, 140, 140)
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
	at := func(r mygo.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }
	v.Press(at(classic))
	if pressed := controlAccess(t, v, mygo.RoleButton, "Classic").Bounds; pressed.W >= classic.W || pressed.Y <= classic.Y {
		t.Fatalf("Classic press did not shrink around the center: %+v from %+v", pressed, classic)
	}
	v.Release(at(classic))
	v.Press(at(clean))
	if pressed := controlAccess(t, v, mygo.RoleButton, "Clean").Bounds; pressed.W != clean.W || pressed.Y != clean.Y+1 {
		t.Fatalf("Clean press did not nudge down: %+v from %+v", pressed, clean)
	}
}
