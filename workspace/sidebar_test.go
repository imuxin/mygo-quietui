package workspace

import (
	"slices"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	quiet "github.com/imuxin/mygo-quietui/ui"
)

func closeSidebarValue(t *testing.T, got, want float32) {
	t.Helper()
	if absSidebar(got-want) > .001 {
		t.Fatalf("got %.6f, want %.6f", got, want)
	}
}

// Reference samples from sidebar_drag.rs at 60 Hz, four integration substeps
// per frame. These include the pill overshoot and the much faster switch wash.
func TestSidebarReferenceFrames(t *testing.T) {
	f := sidebarFrame{dt: 1.0 / 60}
	p := sidebarPill{}
	p.selectRow(&f, "one", mygo.Rect{W: 200, H: 30})
	for n := 1; n <= 120; n++ {
		p.selectRow(&f, "two", mygo.Rect{Y: 62, W: 200, H: 30})
		switch n {
		case 1:
			closeSidebarValue(t, p.pos.rect().Y, 3.929288)
		case 6:
			closeSidebarValue(t, p.pos.rect().Y, 45.525383)
		case 12:
			closeSidebarValue(t, p.pos.rect().Y, 62.695042)
		}
	}
	if p.travel || p.pos.rect().Y != 62 {
		t.Fatalf("selection failed to settle: %+v", p)
	}
	fx := sidebarFX{pop: sidebarFade{p: 1}}
	for range 6 {
		fx.step(&f, "a", "a")
	}
	closeSidebarValue(t, fx.hover.p, .849918)
	switching, leaving := fx, fx
	for range 3 {
		switching.step(&f, "a", "b")
		leaving.step(&f, "a", "")
	}
	closeSidebarValue(t, switching.hover.p, .229628)
	closeSidebarValue(t, leaving.hover.p, .717330)
	deep := springAt(mygo.Rect{Y: 449994})
	for range 160 {
		f.place(&deep, mygo.Rect{Y: 450000})
	}
	if deep.rect().Y != 450000 || deep.velocity[1] != 0 {
		t.Fatal("deep row did not settle")
	}
	for _, sample := range []struct {
		open                                   bool
		from, span, full, dt, duration, height float32
	}{
		{true, 0, 31, 31, .075, .15, 27.125}, {false, 31, 31, 31, .06, .12, 3.875},
		{true, 0, 310, 620, .125, .25, 271.25}, {false, 620, 310, 620, .1, .2, 38.75},
	} {
		d := sidebarDrawer{opening: sample.open, h: sample.from}
		if !d.step(sample.dt, sample.span, sample.full) {
			t.Fatal("drawer finished at half time")
		}
		closeSidebarValue(t, d.duration, sample.duration)
		closeSidebarValue(t, d.h, sample.height)
		d.step(sample.duration, sample.span, sample.full)
		if sample.open {
			closeSidebarValue(t, d.h, sample.full)
		} else {
			closeSidebarValue(t, d.h, 0)
		}
	}
}

type sidebarFixture struct {
	entries []Entry
	props   SidebarProps
	state   *sidebarState
}

func sidebarFixtureTree() []Entry {
	return []Entry{{ID: "journal", Title: "手记", Children: []Entry{
		{ID: "alpha", Title: "Alpha"}, {ID: "field", Title: "Field", Children: []Entry{{ID: "bird", Title: "Bird"}}}, {ID: "zeta", Title: "Zeta"},
	}}, {ID: "shelf", Title: "书桌", Children: []Entry{{ID: "notes", Title: "Notes"}}}}
}

func (h *sidebarFixture) mount(height float32) *mygo.Tester {
	return mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Absolute().Left(24).Top(27).Width(260).Height(height).Children(func() {
			el := Sidebar(c, h.entries, h.props)
			h.state = mygo.Local(el, sidebarKey{}, newSidebarState)
		})
	}, 370, 370, mygo.TesterOptions{Now: time.Unix(100, 0)})
}

func sidebarItem(t *testing.T, tt *mygo.Tester, title string) mygo.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(mygo.RoleTreeItem, title)
	if !ok {
		t.Fatalf("missing tree item %q, labels %v", title, tt.Texts())
	}
	return a
}

func sidebarCenter(r mygo.Rect) mygo.Point { return mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func TestSidebarNativeTreeDrawerAndViewport(t *testing.T) {
	h := &sidebarFixture{entries: sidebarFixtureTree(), props: SidebarProps{Selected: "alpha", Expanded: map[string]bool{"journal": true, "shelf": true}}}
	var selections []string
	h.props.OnSelect = func(id string) { selections = append(selections, id); h.props.Selected = id }
	tt := h.mount(160)
	if _, ok := tt.AccessByRole(mygo.RoleTree, "侧栏导航"); !ok {
		t.Fatal("missing labelled tree")
	}
	a, b, heading := sidebarItem(t, tt, "Alpha"), sidebarItem(t, tt, "Field"), sidebarItem(t, tt, "手记")
	if !a.Selected || !a.Focusable || a.Level != 2 || !heading.Expanded || !b.Expandable || b.Expanded {
		t.Fatalf("tree semantics: %+v %+v %+v", a, b, heading)
	}
	if a.Bounds.X != 38 || a.Bounds.W < 180 || a.Bounds.H != 30 || a.Bounds.Y != 58 || b.Bounds.Y-a.Bounds.Y != 31 {
		t.Fatalf("first layout: %+v %+v", a.Bounds, b.Bounds)
	}
	tt.Key(0, mygo.KeyTab)
	if !tt.Focused("Alpha") {
		t.Fatal("Tab did not enter on the selected row")
	}
	tt.Key(0, mygo.KeyDown)
	tt.Key(0, mygo.KeyRight)
	if !h.props.Expanded["field"] {
		t.Fatal("Right did not update caller's expanded map")
	}
	tt.Advance(50 * time.Millisecond)
	d := h.state.drawers["field"]
	if d == nil || d.h <= 0 || d.h >= 31 {
		t.Fatalf("no intermediate drawer: %+v", d)
	}
	bird := sidebarItem(t, tt, "Bird")
	child := h.state.rows[h.state.index["bird"]]
	if bird.Level != 3 || bird.Bounds.X != a.Bounds.X+14 || !child.clipped || child.contains(mygo.Point{X: child.box.X + 8, Y: child.hi + 1}) {
		t.Fatalf("revealed child %+v, clip %+v", bird, child)
	}
	closeSidebarValue(t, sidebarItem(t, tt, "Zeta").Bounds.Y, b.Bounds.Y+31+d.h)
	tt.Key(0, mygo.KeyRight)
	tt.Key(0, mygo.KeyEnter)
	if !tt.Focused("Bird") || !slices.Equal(selections, []string{"bird"}) {
		t.Fatalf("activations %v", selections)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Key(0, mygo.KeyLeft)
	tt.Key(0, mygo.KeyLeft)
	if h.props.Expanded["field"] {
		t.Fatal("Left did not close the folder")
	}
	if _, ok := tt.AccessByRole(mygo.RoleTreeItem, "Bird"); ok {
		t.Fatal("closing face still participates in native traversal")
	}
	tt.Advance(350 * time.Millisecond)
	if h.state.drawers["field"] != nil || len(h.state.closing) != 0 {
		t.Fatal("closing drawer did not settle")
	}
	if err := tt.Click("展开 Field"); err != nil || !h.props.Expanded["field"] {
		t.Fatalf("pointer disclosure: %v, state %v", err, h.props.Expanded)
	}
	tt.Key(0, mygo.KeyEnd)
	tt.Advance(300 * time.Millisecond)
	if !tt.Focused("Notes") || h.state.scroll.Y <= 0 || sidebarItem(t, tt, "Notes").Bounds.H <= 0 {
		t.Fatalf("End after opening: focus=%v last=%+v scroll=%.1f/%.1f scene=%+v", tt.Focused("Notes"), sidebarItem(t, tt, "Notes"), h.state.scroll.Y, h.state.scroll.MaxY, h.state.bounds)
	}
	tt.Key(0, mygo.KeyA)
	if !tt.Focused("Alpha") {
		t.Fatal("typeahead did not return to Alpha")
	}
	if Sidebar(nil, nil).Valid() {
		t.Fatal("nil context mounted a sidebar")
	}
}

func TestSidebarPointerHoverSwitchAndExit(t *testing.T) {
	h := &sidebarFixture{entries: []Entry{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}}
	tt := h.mount(160)
	a, b := sidebarCenter(sidebarItem(t, tt, "Alpha").Bounds), sidebarCenter(sidebarItem(t, tt, "Beta").Bounds)
	frame := time.Second / 60
	tt.Move(a.X, a.Y)
	tt.Advance(6 * frame)
	closeSidebarValue(t, h.state.fx["a"].hover.p, .849918)
	tt.Move(b.X, b.Y)
	tt.Advance(3 * frame)
	closeSidebarValue(t, h.state.fx["a"].hover.p, .229628)
	closeSidebarValue(t, h.state.fx["b"].hover.p, .532714)
	tt.Move(350, 350)
	tt.Advance(3 * frame)
	closeSidebarValue(t, h.state.fx["b"].hover.p, .592286)
	tt.Press(a.X, a.Y)
	tt.Move(b.X, b.Y)
	if h.state.drag != nil {
		t.Fatal("navigation-only tree armed a move")
	}
	tt.Release(b.X, b.Y)
}

func TestSidebarDragDwellDropAndLanding(t *testing.T) {
	h := &sidebarFixture{entries: sidebarFixtureTree(), props: SidebarProps{Expanded: map[string]bool{"journal": true, "shelf": true}, Selected: "alpha"}}
	var moves [][3]string
	h.props.OnMove = func(id, parent, before string) bool {
		moves = append(moves, [3]string{id, parent, before})
		if id != "zeta" || parent != "field" || before != "bird" {
			return false
		}
		kids := h.entries[0].Children
		kids[1].Children = slices.Insert(kids[1].Children, 0, kids[2])
		h.entries[0].Children = kids[:2]
		return true
	}
	tt := h.mount(250)
	from, to := sidebarCenter(sidebarItem(t, tt, "Zeta").Bounds), sidebarCenter(sidebarItem(t, tt, "Field").Bounds)
	tt.Press(from.X, from.Y)
	tt.Move(from.X+3, from.Y)
	if h.state.drag == nil || h.state.drag.started {
		t.Fatal("3pt motion should still be a click")
	}
	tt.Move(from.X+4, from.Y)
	if h.state.lifted() == nil {
		t.Fatal("4pt motion did not lift")
	}
	tt.Move(to.X+7, to.Y)
	tt.Advance(100 * time.Millisecond)
	d := h.state.drag
	if d.hover != "field" || d.parent != "field" || h.state.zone == nil || h.state.slot == nil || d.lift.p <= .9 {
		t.Fatalf("drag preview: %+v", d)
	}
	ghost := h.state.ghost()
	closeSidebarValue(t, ghost.X+3*d.lift.p+h.state.bounds.X+d.grab.X, to.X+7)
	closeSidebarValue(t, ghost.Y+d.lift.p+h.state.bounds.Y+d.grab.Y, to.Y)
	tt.Advance(349 * time.Millisecond)
	if h.props.Expanded["field"] {
		t.Fatal("folder opened before 450ms")
	}
	tt.Advance(time.Millisecond)
	tt.Frame() // 60 Hz refreshes fall a few nanoseconds before this deadline.
	if !h.props.Expanded["field"] {
		t.Fatalf("stationary dwell: hover %q, elapsed %v", d.hover, tt.Now().Sub(d.hoverSince))
	}
	tt.Advance(180 * time.Millisecond)
	tt.Frame() // compare the last ghost and the first real row at the same time
	ghost = h.state.ghost()
	tt.Release(to.X+7, to.Y)
	if !slices.Equal(moves, [][3]string{{"zeta", "field", "bird"}}) || h.state.drag != nil || h.state.slot != nil {
		t.Fatalf("release: moves=%v drag=%+v", moves, h.state.drag)
	}
	fx := h.state.fx["zeta"]
	closeSidebarValue(t, fx.pos.rect().X, ghost.X)
	closeSidebarValue(t, fx.pos.rect().Y, ghost.Y)
	if fx.lift.p < .95 || fx.glow.p < .99 || !tt.Focused("Zeta") {
		t.Fatalf("landing state: %+v, focus %v", fx, tt.Focused("Zeta"))
	}
	tt.Advance(2 * time.Second)
	item := sidebarItem(t, tt, "Zeta")
	if item.Level != 3 || item.Bounds.X != 52 || fx.lift.p != 0 || fx.glow.p != 0 {
		t.Fatalf("settled drop: %+v %+v", item, fx)
	}
}

func TestSidebarPinnedReorderAndCanceledDrops(t *testing.T) {
	for _, how := range []string{"drop", "outside", "escape", "capture loss", "rejected"} {
		t.Run(how, func(t *testing.T) {
			h := &sidebarFixture{entries: []Entry{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Cedar"}}}
			var moves [][3]string
			var opens []string
			h.props.OnSelect = func(id string) { opens = append(opens, id) }
			h.props.OnMove = func(id, parent, before string) bool {
				moves = append(moves, [3]string{id, parent, before})
				if how != "drop" {
					return false
				}
				h.entries = []Entry{h.entries[1], h.entries[2], h.entries[0]}
				return true
			}
			tt := h.mount(180)
			if err := tt.Click("Alpha"); err != nil || !slices.Equal(opens, []string{"a"}) {
				t.Fatalf("pin click %v %v", err, opens)
			}
			start, end := sidebarCenter(sidebarItem(t, tt, "Alpha").Bounds), sidebarCenter(sidebarItem(t, tt, "Cedar").Bounds)
			end.X += 32
			end.Y += 4
			tt.Press(start.X, start.Y)
			tt.Move(end.X, end.Y)
			tt.Advance(250 * time.Millisecond)
			d := h.state.lifted()
			if d == nil || !d.flat || d.slot != 2 {
				t.Fatalf("wrong pin slot: %+v", d)
			}
			closeSidebarValue(t, h.state.ghost().X+3*d.lift.p, d.original.box.X)
			if h.state.fx["b"].pos.rect().Y >= 4 {
				t.Fatalf("pin did not make room: %+v", h.state.fx["b"].pos.rect())
			}
			switch how {
			case "escape":
				tt.Key(0, mygo.KeyEscape)
				tt.Release(end.X, end.Y)
			case "capture loss":
				tt.CancelPress()
			case "outside":
				tt.Release(350, 350)
			default:
				tt.Release(end.X, end.Y)
			}
			if h.state.drag != nil || len(opens) != 1 {
				t.Fatalf("release left a drag or activated: %+v %v", h.state.drag, opens)
			}
			if how == "drop" || how == "rejected" {
				if !slices.Equal(moves, [][3]string{{"a", "", ""}}) {
					t.Fatalf("commit calls %v", moves)
				}
			} else if len(moves) != 0 {
				t.Fatalf("cancel committed: %v", moves)
			}
			tt.Advance(2 * time.Second)
			y := float32(27)
			if how == "drop" {
				y += 62
			}
			closeSidebarValue(t, sidebarItem(t, tt, "Alpha").Bounds.Y, y)
		})
	}
}

func TestSidebarSelectionPaintTracksTravel(t *testing.T) {
	h := &sidebarFixture{entries: []Entry{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Cedar"}}, props: SidebarProps{Selected: "a"}}
	h.props.OnSelect = func(id string) { h.props.Selected = id }
	tt := h.mount(150)
	if err := tt.Click("Cedar"); err != nil {
		t.Fatal(err)
	}
	frame := time.Second / 60
	tt.Advance(frame)
	closeSidebarValue(t, h.state.pill.pos.rect().Y, 3.929288)
	tt.Advance(5 * frame)
	closeSidebarValue(t, h.state.pill.pos.rect().Y, 45.525383)
	// Sample the blank end of the row. The selection paint has left Alpha
	// and is between Beta and Cedar at this refresh.
	pixels := tt.Image()
	if pixels.RGBAAt(245, 87) == pixels.RGBAAt(245, 42) {
		t.Fatal("native drawing did not paint the traveling selection")
	}
}

func TestSidebarTreeInsertionAndLiftedSection(t *testing.T) {
	h := &sidebarFixture{entries: sidebarFixtureTree(), props: SidebarProps{Expanded: map[string]bool{"journal": true, "field": true, "shelf": true}}}
	var moves [][3]string
	h.props.OnMove = func(id, parent, before string) bool {
		moves = append(moves, [3]string{id, parent, before})
		switch id {
		case "zeta":
			kids := h.entries[0].Children
			h.entries[0].Children = []Entry{kids[2], kids[0], kids[1]}
		case "journal":
			slices.Reverse(h.entries)
		}
		return true
	}
	tt := h.mount(290)
	alpha, zeta := sidebarItem(t, tt, "Alpha").Bounds, sidebarCenter(sidebarItem(t, tt, "Zeta").Bounds)
	tt.Press(zeta.X, zeta.Y)
	tt.Move(zeta.X, alpha.Y+1)
	tt.Advance(100 * time.Millisecond)
	if h.state.drag == nil || h.state.drag.parent != "journal" || h.state.drag.slot != 1 {
		t.Fatalf("tree insertion: %+v", h.state.drag)
	}
	tt.Release(zeta.X, alpha.Y+1)
	tt.Advance(time.Second)
	if !slices.Equal(moves, [][3]string{{"zeta", "journal", "alpha"}}) || !(sidebarItem(t, tt, "Zeta").Bounds.Y < sidebarItem(t, tt, "Alpha").Bounds.Y) {
		t.Fatalf("sibling insertion: %v", moves)
	}
	heading := sidebarCenter(sidebarItem(t, tt, "手记").Bounds)
	tt.Press(heading.X, heading.Y)
	tt.Move(heading.X, 274)
	tt.Advance(50 * time.Millisecond)
	if _, ok := h.state.index["field"]; ok || len(h.state.closing) == 0 || h.state.drag.parent != "" {
		t.Fatalf("section did not fold into its old place: %+v", h.state.drag)
	}
	tt.Release(heading.X, 274)
	tt.Advance(time.Second)
	if !slices.Equal(moves, [][3]string{{"zeta", "journal", "alpha"}, {"journal", "", ""}}) || !sidebarItem(t, tt, "手记").Expanded || !sidebarItem(t, tt, "Field").Expanded {
		t.Fatalf("section drop: moves %v", moves)
	}
	closeSidebarValue(t, sidebarItem(t, tt, "手记").Bounds.Y-sidebarItem(t, tt, "Notes").Bounds.Y, 31+12)
}

func TestSidebarDrawerReversal(t *testing.T) {
	h := &sidebarFixture{entries: sidebarFixtureTree(), props: SidebarProps{Expanded: map[string]bool{"journal": true}}}
	tt := h.mount(260)
	open := h.props.Expanded
	open["field"] = true
	tt.Frame()
	tt.Advance(2 * (time.Second / 60))
	first := h.state.drawers["field"].h
	open["field"] = false
	tt.Frame()
	d := h.state.drawers["field"]
	if d == nil || d.opening || len(h.state.closing) != 1 {
		t.Fatalf("missing closing face: %+v", d)
	}
	closeSidebarValue(t, d.from, first)
	closeSidebarValue(t, d.duration, .12)
	tt.Advance(2 * (time.Second / 60))
	second := d.h
	open["field"] = true
	tt.Frame()
	d = h.state.drawers["field"]
	if d == nil || !d.opening || !(0 < second && second < first) {
		t.Fatalf("reversal: %+v, heights %.3f and %.3f", d, first, second)
	}
	closeSidebarValue(t, d.from, second)
	tt.Advance(time.Second)
	if len(h.state.drawers) != 0 || len(h.state.closing) != 0 || sidebarItem(t, tt, "Bird").Offscreen {
		t.Fatal("reopened drawer did not settle")
	}
}

func TestSidebarNamedViewports(t *testing.T) {
	pins := []Entry{{ID: "one", Title: "置顶一"}, {ID: "two", Title: "置顶二"}, {ID: "three", Title: "置顶三"}}
	tt := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).FillWidth().FillHeight().Children(func() {
			Sidebar(c.Key("pins"), pins).Height(101).Shrink(0).Label("置顶文档")
			Sidebar(c.Key("tree"), sidebarFixtureTree()).Grow(1).Label("文档目录")
		})
	}, 280, 320, mygo.TesterOptions{Now: time.Unix(1, 0)})
	p, hasPins := tt.AccessByRole(mygo.RoleTree, "置顶文档")
	d, hasTree := tt.AccessByRole(mygo.RoleTree, "文档目录")
	if !hasPins || !hasTree || p.Bounds.H != 101 || d.Bounds.Y != 101 || d.Bounds.H != 219 || sidebarItem(t, tt, "置顶三").Offscreen {
		t.Fatalf("named sidebar viewports: %+v %+v", p, d)
	}
}

func TestSidebarEmptyAndControlledExpansion(t *testing.T) {
	h := &sidebarFixture{}
	tt := h.mount(130)
	h.entries = []Entry{{ID: "empty", Children: []Entry{}}, {ID: "pages", Title: "Pages", Children: []Entry{{ID: "one", Title: "One"}}}}
	tt.Frame()
	if !sidebarItem(t, tt, "empty").Expandable || !sidebarItem(t, tt, "Pages").Expanded {
		t.Fatal("empty or default-open folder semantics lost")
	}
	h.props.Expanded = map[string]bool{}
	tt.Frame()
	if sidebarItem(t, tt, "Pages").Expanded {
		t.Fatal("controlled false was ignored")
	}
	h.props.Expanded["pages"] = true
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	if r := sidebarItem(t, tt, "One"); r.Level != 2 {
		t.Fatalf("wrong reopened level %+v", r)
	}
}

func TestSidebarRowMenus(t *testing.T) {
	var ran []string
	h := &sidebarFixture{entries: sidebarFixtureTree(), props: SidebarProps{Expanded: map[string]bool{"journal": true}}}
	h.props.OnSelect = func(id string) { ran = append(ran, "select "+id); h.props.Selected = id }
	h.props.OnMove = func(string, string, string) bool { return true }
	h.props.Menu = func(e Entry) []quiet.MenuItem {
		if e.ID == "shelf" {
			return nil
		}
		return []quiet.MenuItem{{Label: "重命名", OnSelect: func() { ran = append(ran, "rename "+e.ID) }}}
	}
	h.props.New = func(e Entry) []quiet.MenuItem {
		return []quiet.MenuItem{{Label: "文档", OnSelect: func() { ran = append(ran, "new in "+e.ID) }}}
	}
	tt := h.mount(220)
	alpha := sidebarItem(t, tt, "Alpha").Bounds
	more, ok := tt.Find("“Alpha”的菜单")
	if !ok || more.W != 24 || more.X+more.W != alpha.X+alpha.W-4 {
		t.Fatalf("Alpha's … button = %+v, found %v, row %+v", more, ok, alpha)
	}
	if _, ok := tt.Find("在“Alpha”中新建"); ok {
		t.Fatal("a document row has a + button")
	}
	if _, ok := tt.Find("“书桌”的菜单"); ok {
		t.Fatal("an empty menu made a … button")
	}
	if _, ok := tt.Find("在“书桌”中新建"); !ok {
		t.Fatal("a folder row lacks its + button")
	}
	if err := tt.Click("“Alpha”的菜单"); err != nil {
		t.Fatal(err)
	}
	if h.state.drag != nil || len(ran) != 0 {
		t.Fatalf("the … press reached the row: drag %v, ran %v", h.state.drag, ran)
	}
	if err := tt.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("在“书桌”中新建"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("文档"); err != nil {
		t.Fatal(err)
	}
	if err := tt.RightClick("Field"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"rename alpha", "new in shelf", "rename field"}; !slices.Equal(ran, want) {
		t.Fatalf("ran %q, want %q", ran, want)
	}
	// Clicking "…" must not block subsequent keyboard activation on rows.
	if err := tt.Click("“Alpha”的菜单"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, mygo.KeyEscape)
	tt.Key(0, mygo.KeyDown)
	if !tt.Focused("Field") {
		t.Fatalf("Down after closing Alpha's menu did not reach Field")
	}
	tt.Key(0, mygo.KeyEnter)
	if len(ran) == 0 || ran[len(ran)-1] != "select field" {
		t.Fatalf("Enter after clicking … did not activate Field: ran %q", ran)
	}
}

func TestSidebarInlineRename(t *testing.T) {
	var selected []string
	var results []struct {
		id, title string
		commit    bool
	}
	h := &sidebarFixture{entries: sidebarFixtureTree(), props: SidebarProps{Expanded: map[string]bool{"journal": true}}}
	h.props.OnSelect = func(id string) { selected = append(selected, id); h.props.Selected = id }
	h.props.OnMove = func(string, string, string) bool { return true }
	h.props.Menu = func(e Entry) []quiet.MenuItem {
		return []quiet.MenuItem{{Label: "重命名", OnSelect: func() { h.props.Renaming = e.ID }}}
	}
	h.props.OnRename = func(id, title string, commit bool) {
		h.props.Renaming = ""
		results = append(results, struct {
			id, title string
			commit    bool
		}{id, title, commit})
		if commit && title != "" {
			for i := range h.entries[0].Children {
				if h.entries[0].Children[i].ID == id {
					h.entries[0].Children[i].Title = title
				}
			}
		}
	}
	tt := h.mount(220)

	// Start rename from the row's "…" menu: field takes focus with all text selected.
	if err := tt.Click("“Alpha”的菜单"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("重命名"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Focused("重命名 Alpha") {
		t.Fatalf("inline rename field did not take focus, texts=%v", tt.Texts())
	}
	if _, ok := tt.Find("“Alpha”的菜单"); ok {
		t.Fatal("row action buttons remained visible while renaming")
	}
	// Up/Down stay inside the rename field instead of moving tree focus.
	tt.Key(0, mygo.KeyDown)
	tt.Key(0, mygo.KeyUp)
	if !tt.Focused("重命名 Alpha") {
		t.Fatal("Up/Down moved focus out of the inline rename field")
	}
	// Typing replaces the initially selected title; Enter commits and returns focus.
	tt.Type("新标题")
	tt.Key(0, mygo.KeyEnter)
	if len(results) != 1 || results[0].id != "alpha" || results[0].title != "新标题" || !results[0].commit {
		t.Fatalf("Enter commit = %+v", results)
	}
	sidebarItem(t, tt, "新标题")
	if !tt.Focused("新标题") {
		t.Fatal("focus did not return to the renamed row after Enter")
	}

	// Escape cancels without applying the draft and returns focus to the row.
	h.props.Renaming = "zeta"
	tt.Frame()
	if !tt.Focused("重命名 Zeta") {
		t.Fatal("rename field for Zeta did not take focus")
	}
	// Clicking inside the field must neither arm a drag nor activate the row.
	fieldBox, ok := tt.Find("重命名 Zeta")
	if !ok {
		t.Fatal("missing rename field bounds for Zeta")
	}
	tt.ClickAt(fieldBox.X+fieldBox.W/2, fieldBox.Y+fieldBox.H/2)
	if h.state.drag != nil || len(selected) != 0 {
		t.Fatalf("click inside rename field reached row: drag=%v selected=%v", h.state.drag, selected)
	}
	tt.Type("草稿")
	tt.Key(0, mygo.KeyEscape)
	if len(results) != 2 || results[1].id != "zeta" || results[1].commit {
		t.Fatalf("Escape cancel = %+v", results)
	}
	sidebarItem(t, tt, "Zeta")
	if !tt.Focused("Zeta") {
		t.Fatal("focus did not return to Zeta after Escape")
	}

	// Clicking another row blurs and commits the edit without stealing focus.
	h.props.Renaming = "zeta"
	tt.Frame()
	tt.Type("失焦提交")
	fieldRow := sidebarItem(t, tt, "Field").Bounds
	tt.ClickAt(fieldRow.X+fieldRow.W/2, fieldRow.Y+fieldRow.H/2)
	if len(results) != 3 || results[2].id != "zeta" || results[2].title != "失焦提交" || !results[2].commit {
		t.Fatalf("blur commit = %+v", results)
	}
	sidebarItem(t, tt, "失焦提交")
}
