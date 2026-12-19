package sample

import (
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	doc "github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token/preset"
)

const blockInventory = "Text Heading Bullet Ordered Todo Code Quote Callout Divider Image Table Grid Column SubPageList Countdown File Board DataTable Raw"
const inlineInventory = "Equation File Button Reminder DocLink Other"

func typeName(v any) string {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Name() {
	case "Picture":
		return "Image"
	case "OtherInline":
		return "Other"
	}
	return t.Name()
}
func assertInventory(t *testing.T, got []string, want string) {
	t.Helper()
	expected := strings.Fields(want)
	slices.Sort(got)
	slices.Sort(expected)
	if !slices.Equal(got, expected) {
		t.Errorf("inventory %v, expected %v", got, expected)
	}
}

func TestGalleryCoversQuietModel(t *testing.T) {
	pages := Pages(time.Unix(1700000000, 0), nil, nil)
	blocks, inlines := map[string]bool{}, map[string]bool{}
	levels := [10]bool{}
	var marks [8]bool
	var walk func(doc.Blocks)
	walk = func(seq doc.Blocks) {
		for _, b := range seq {
			blocks[typeName(b.Content)] = true
			switch obj := b.Content.(type) {
			case doc.Heading:
				levels[obj.Level] = true
			case *doc.Table:
				for r := 0; r < obj.Rows(); r++ {
					for c := 0; c < obj.Columns(); c++ {
						cell := obj.At(r, c)
						bounds := cell.Bounds()
						if bounds.Top == r && bounds.Left == c {
							walk(cell.Blocks)
						}
					}
				}
			}
			for _, run := range b.Text {
				if run.Object != nil {
					inlines[typeName(run.Object)] = true
				}
				m := run.Marks
				for i, on := range []bool{m.Bold, m.Italic, m.Underline, m.Strike, m.Code, m.Link != "", m.Color.A > 0, m.Background.A > 0} {
					marks[i] = marks[i] || on
				}
			}
			walk(b.Children)
		}
	}
	for _, ch := range Chapters() {
		if !strings.HasPrefix(ch.ID, "doc-") || pages[ch.ID] == nil {
			t.Fatal(ch)
		}
		walk(pages[ch.ID].Blocks)
	}
	assertInventory(t, slices.Collect(maps.Keys(blocks)), blockInventory)
	assertInventory(t, slices.Collect(maps.Keys(inlines)), inlineInventory)
	if slices.Contains(levels[1:], false) || slices.Contains(marks[:], false) {
		t.Fatalf("heading or rich mark absent: %v, %v", levels, marks)
	}
	t.Run("upstream declarations", func(t *testing.T) {
		model, err := os.ReadFile("../../../quiet-md/crates/core/src/model.rs")
		if os.IsNotExist(err) {
			t.Skip("sibling upstream checkout is optional")
		}
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string]string{"BlockKind": blockInventory, "InlineKind": inlineInventory} {
			_, body, ok := strings.Cut(string(model), "pub enum "+name+" {")
			if !ok {
				t.Fatalf("missing %s", name)
			}
			body, _, _ = strings.Cut(body, "\n}")
			variants := regexp.MustCompile(`(?m)^    ([A-Z][A-Za-z]+)\b`).FindAllStringSubmatch(body, -1)
			var names []string
			for _, m := range variants {
				names = append(names, m[1])
			}
			for _, expected := range strings.Fields(want) {
				if !slices.Contains(names, expected) {
					t.Errorf("%s upstream missing QuietUI variant %q (upstream has %v)", name, expected, names)
				}
			}
		}
	})
}

func guardTester(t *testing.T, tt *mygo.Tester) *mygo.Tester {
	t.Helper()
	t.Cleanup(func() {
		defer tt.Close()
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
	})
	return tt
}

func TestEveryStoryRendersInBothAppearances(t *testing.T) {
	for _, ch := range Chapters() {
		t.Run(ch.ID, func(t *testing.T) {
			now := time.Unix(1700000000, 0)
			page := Pages(now, nil, nil)[ch.ID]
			tt := guardTester(t, mygo.NewTesterWith(func() {
				theme.ApplyThemes(preset.Light(), preset.Dark())
				mygo.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { page.View() })
			}, 690, 480, mygo.TesterOptions{Now: now}))
			r, ok := tt.Find(page.Title.String())
			if !ok || r.H < 32 || r.W < 100 {
				t.Fatalf("title layout: %+v", r)
			}
			light := tt.Image().RGBAAt(30, 230)
			if page.Cover != nil {
				light = tt.Image().RGBAAt(30, 330)
			}
			tt.SetDark(true)
			tt.Frame()
			y := 230
			if page.Cover != nil {
				y = 330
			}
			if tt.Image().RGBAAt(30, y) == light {
				t.Fatal("paper did not change in the dark appearance")
			}
		})
	}
}

func TestLiveTemplateCreatesIndependentPages(t *testing.T) {
	var opened string
	pages := Pages(time.Unix(1700000000, 0), nil, func(id string) { opened = id })
	p := pages["doc-inline"]
	var create, follow *doc.Button
	for _, b := range p.Blocks {
		for _, run := range b.Text {
			switch button := run.Object.(type) {
			case doc.Button:
				if button.Action == doc.DuplicatePage {
					create = &button
				}
			case *doc.Button:
				if button.Action == doc.FollowPage {
					follow = button
				}
			}
		}
	}
	if create == nil || follow == nil {
		t.Fatal("action buttons absent")
	}
	create.Activate()
	one := pages[opened]
	create.Activate()
	two := pages[opened]
	if one == nil || two == nil || one == two || one.Blocks[1] == two.Blocks[1] {
		t.Fatal("template did not create independent editable pages")
	}
	follow.Activate()
	if follow.Label != "已关注" {
		t.Fatal("follow action left the sample unchanged")
	}
}
