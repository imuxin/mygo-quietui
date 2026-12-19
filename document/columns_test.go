package document

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

func TestColumnPinAndInsertionFrames(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		name := "full motion"
		if reduced {
			name = "reduced motion"
		}
		t.Run(name, func(t *testing.T) {
			left, right := New(Column{Ratio: 1}, P("左栏")), New(Column{Ratio: 1}, P("右栏"))
			grid := New(Grid{}, left, right)
			tt := guardTester(t, mygo.NewTesterWith(func() {
				mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24)).Children(func() { grid.View() })
			}, 760, 200, mygo.TesterOptions{Now: time.Unix(100, 0), ReduceMotion: reduced, Preferences: mygo.Preferences{ReduceMotion: reduced}}))
			const add = "在第 1 栏后新增分栏"
			edge, pin := bounds(t, tt, "调整第 1 栏宽度"), bounds(t, tt, add)
			if pin.W != 16 || pin.H != 16 || !closeCoord(pin.Y, edge.Y-15) {
				t.Fatalf("pin %v, gap %v", pin, edge)
			}
			tt.MoveTo(centerPt(edge))
			paint := mygo.Rect{X: pin.X - 3, Y: pin.Y - 8, W: 22, H: 24}
			dot := region(tt.Image(), paint)
			tt.MoveTo(centerPt(pin))
			tt.Advance(66 * time.Millisecond)
			half := region(tt.Image(), paint)
			tt.MoveTo(centerPt(edge))
			if !bytes.Equal(dot, region(tt.Image(), paint)) {
				t.Fatal("leaving the expanding pin did not restore its gap dot")
			}
			tt.MoveTo(centerPt(pin))
			tt.Advance(166 * time.Millisecond)
			full := region(tt.Image(), paint)
			if bytes.Equal(dot, full) || bytes.Equal(half, full) != reduced {
				t.Fatal("150ms pin frames did not follow the motion preference")
			}
			old := bounds(t, tt, "右栏").X
			click(t, tt, add)
			if len(grid.Children) != 3 || grid.Children[0] != left || grid.Children[2] != right || !tt.Focused("编辑文字") {
				t.Fatalf("inserted column and native text focus: %v / %v", grid.Children, tt.Texts())
			}
			start := bounds(t, tt, "右栏").X
			tt.Advance(125 * time.Millisecond)
			mid := bounds(t, tt, "右栏").X
			tt.Advance(150 * time.Millisecond)
			end := bounds(t, tt, "右栏").X
			if end <= old+80 || reduced && start != end || !reduced && !(start+30 < mid && mid+30 < end && math.Abs(float64(mid-(start+end)/2)) < 13) {
				t.Fatalf("250ms width redistribution, old/start/mid/end %.1f / %.1f / %.1f / %.1f", old, start, mid, end)
			}
			tt.Type("中栏的记录")
			tt.Key(0, mygo.KeyEscape)
			if grid.Children[1].Children[0].Text.String() != "中栏的记录" || math.Abs(float64(columnRatio(left)-1.0/3)) > .001 {
				t.Fatalf("insertion lost focus or the source ratio: %+v", grid.Children[1])
			}
			previousWidth := bounds(t, tt, "右栏").X
			edge = bounds(t, tt, "调整第 2 栏宽度")
			x, y := center(edge)
			tt.Press(pt(x, y), 0)
			if !tt.HasText("33%") {
				t.Fatal("column resize did not expose the actual shares")
			}
			if _, ok := tt.Find(add); ok {
				t.Fatal("the insertion control stayed active during resize")
			}
			tt.MoveTo(pt(x+40, y))
			tt.Release(pt(x+40, y))
			if bounds(t, tt, "右栏").X < previousWidth+22 {
				t.Fatal("the inserted column's gap did not resize its neighbors")
			}
		})
	}
}

func TestTrailingColumnPinStopsAtTen(t *testing.T) {
	grid := New(Grid{})
	for range maxColumns - 1 {
		grid.Children = append(grid.Children, New(Column{Ratio: 1}, P("记录")))
	}
	tt := guardTester(t, mygo.NewTester(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40, 32)).Children(func() { grid.View() })
	}, 830, 210))
	click(t, tt, "在第 9 栏后新增分栏")
	if len(grid.Children) != 10 || !tt.Focused("编辑文字") {
		t.Fatalf("trailing pin produced %d columns, editor focus %v, controls %v", len(grid.Children), tt.Focused("编辑文字"), tt.Texts())
	}
	if _, ok := tt.Find("在第 1 栏后新增分栏"); ok {
		t.Fatal("a saturated grid still offered insertion")
	}
	if _, ok := tt.Find("调整第 1 栏宽度"); !ok {
		t.Fatal("resizing disappeared at the insertion limit")
	}
}

func TestColumnsStackByContentWidthAndReadOnly(t *testing.T) {
	grid := New(Grid{}, New(Column{}, P("左")), New(Column{}, P("右")))
	tt := guardTester(t, mygo.NewTester(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40, 55)).Children(func() { grid.View() })
	}, 687, 240))
	if a, b := bounds(t, tt, "左"), bounds(t, tt, "右"); !closeCoord(a.X, b.X) || b.Y <= a.Y {
		t.Fatalf("577pt content did not stack: %v / %v", a, b)
	}
	const pin = "在第 1 栏后新增分栏"
	if _, ok := tt.Find(pin); ok {
		t.Fatal("stacked grid kept the horizontal insertion control")
	}
	tt.Resize(688, 240)
	if a, b := bounds(t, tt, "左"), bounds(t, tt, "右"); b.X <= a.X || !closeCoord(a.Y, b.Y) {
		t.Fatalf("578pt content did not switch to columns: %v / %v", a, b)
	}
	tt.Key(0, mygo.KeyTab)
	if !tt.Focused(pin) {
		t.Fatalf("Tab did not reveal the authoring pin: %v", tt.Texts())
	}
	tt.Key(0, mygo.KeySpace)
	if len(grid.Children) != 3 {
		t.Fatal("Space on the native pin did not insert a column")
	}
	grid.Content = Grid{ReadOnly: true}
	tt.Frame()
	if _, ok := tt.Find(pin); ok {
		t.Fatal("read-only grid exposed a gap insertion control")
	}
}
