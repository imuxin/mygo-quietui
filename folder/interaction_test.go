package folder

import (
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

func mounted(t *testing.T, props CollectionProps) (*mygo.Tester, *deskView) {
	t.Helper()
	var state *deskView
	tt := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Absolute().Left(26).Top(32).Width(424).Children(func() {
			el := Collection(c, props)
			state = mygo.Local(el, props.FolderID, func() deskView { return deskView{} })
		})
	}, 490, 330, mygo.TesterOptions{Now: time.Unix(1, 0)})
	return tt, state
}

func boxFor(t *testing.T, tt *mygo.Tester, name string) mygo.Rect {
	t.Helper()
	box, ok := tt.Find(name)
	if !ok || box.W <= 0 || box.H <= 0 {
		t.Fatalf("missing %q: %+v", name, box)
	}
	return box
}

func TestPointerPickupReentryAndArrival(t *testing.T) {
	library := testLibrary()
	var moved, opened int
	tt, v := mounted(t, CollectionProps{Library: &library, OnMove: func(doc, folder string) bool { moved++; return library.Move(doc, folder) }, OnOpenDocument: func(string) { opened++ }})
	folder, doc := boxFor(t, tt, "春日手记"), boxFor(t, tt, "新的一页")
	if folder.X != 26 || folder.Y != 32 || doc.X != 250 {
		t.Fatalf("offset desk not laid out: folder=%+v document=%+v", folder, doc)
	}
	if err := tt.Click("新的一页"); err != nil || opened != 1 {
		t.Fatalf("click: %v, %d opens", err, opened)
	}
	grab := pointOn(doc, .21, .73)
	tt.Press(grab.X, grab.Y)
	tt.Move(grab.X-4, grab.Y)
	if v.held == nil || v.held.started {
		t.Fatal("a 4 DIP move started dragging")
	}
	tt.Move(grab.X-6, grab.Y)
	tt.Advance(650 * time.Millisecond)
	d := v.held
	if d == nil || !d.started || abs(d.grab.X-.21) > .001 || abs(d.grab.Y-.73) > .001 {
		t.Fatalf("wrong grab: %+v", d)
	}
	ghost := d.rect.rect()
	if abs(ghost.W-miniW) > .05 || abs(ghost.H-miniH) > .05 || abs(folder.X+ghost.X+d.grab.X*ghost.W-grab.X+6) > .05 || abs(folder.Y+ghost.Y+d.grab.Y*ghost.H-grab.Y) > .05 {
		t.Fatalf("paper deviates from grab at rest: %+v", ghost)
	}
	dest := pointOn(folder, .45, .51)
	tt.Move(dest.X, dest.Y)
	tt.Advance(80 * time.Millisecond)
	fx := v.folder("files")
	if v.held.over.id != "files" || fx.mouth.p <= .18 || fx.dip.p == 0 {
		t.Fatalf("folder has no mouth/entry response: %+v", fx)
	}
	before := fx.mouth.p
	tt.Move(doc.X+12, doc.Y+80)
	tt.Advance(130 * time.Millisecond)
	if v.held.over.id != "" || fx.mouth.p >= before {
		t.Fatal("crossing a document failed to reverse the mouth")
	}
	tt.Move(dest.X, dest.Y)
	tt.Advance(200 * time.Millisecond)
	ghost = v.held.rect.rect()
	expectX := dest.X - folder.X - d.grab.X*miniW
	expectX += (folder.W/2 - miniW/2 - expectX) * .45
	if abs(d.rect.target[0]-expectX) > .001 {
		t.Fatalf("mouth attraction = %v, want %v", d.rect.target[0], expectX)
	}
	tt.Release(dest.X, dest.Y)
	if moved != 1 || opened != 1 || v.held != nil || fx.front != "loose-draft" || fx.arrival == nil || len(library.Contents("files")) != 4 || len(library.Contents("")) != 0 {
		t.Fatalf("drop: moved=%d opened=%d held=%+v folder=%+v members=%v", moved, opened, v.held, fx, library.Contents("files"))
	}
	if got := fx.arrival.rect(); abs(got.X-ghost.X) > .001 || abs(got.Y-ghost.Y) > .001 {
		t.Fatalf("handoff jumped: ghost=%+v arrival=%+v", ghost, got)
	}
	if _, ok := tt.Find("新的一页"); ok {
		t.Fatal("origin still on desk after membership changed")
	}
	tt.Advance(time.Second)
	if fx.arrival != nil || fx.dip.p != 0 {
		t.Fatal("arrival or dip still active after the spring should have settled")
	}
}

func TestPointerMissCancelAndRejectedCommit(t *testing.T) {
	for _, scenario := range []string{"miss", "capture canceled", "escape", "filtered", "rejected commit"} {
		t.Run(scenario, func(t *testing.T) {
			library := testLibrary()
			var opened, moved int
			tt, v := mounted(t, CollectionProps{Library: &library, CanMove: func(string, string) bool { return scenario != "filtered" }, OnMove: func(string, string) bool { moved++; return false }, OnOpenDocument: func(string) { opened++ }})
			folder, doc := boxFor(t, tt, "春日手记"), boxFor(t, tt, "新的一页")
			from, to := pointOn(doc, .64, .32), pointOn(folder, .55, .52)
			tt.Press(from.X, from.Y)
			tt.Move(to.X, to.Y)
			tt.Advance(200 * time.Millisecond)
			if scenario == "filtered" && v.held.over.id != "" {
				t.Fatal("filtered folder opened")
			}
			switch scenario {
			case "capture canceled":
				tt.CancelPress()
			case "escape":
				tt.Key(0, mygo.KeyEscape)
				tt.Release(from.X, from.Y)
			case "miss":
				tt.Release(from.X, from.Y)
			default:
				tt.Release(to.X, to.Y)
			}
			if v.held == nil || !v.held.returning || v.held.over.id != "" {
				t.Fatalf("no spring home: %+v", v.held)
			}
			r := v.held.origin
			if v.held.rect.target != [4]float32{r.X, r.Y, r.W, r.H} {
				t.Fatalf("invalid home target: %v", v.held.rect.target)
			}
			tt.Advance(time.Second)
			wantMoves := 0
			if scenario == "rejected commit" {
				wantMoves = 1
			}
			if moved != wantMoves || opened != 0 || v.held != nil || len(library.Contents("files")) != 3 {
				t.Fatalf("moved=%d opened=%d held=%+v", moved, opened, v.held)
			}
		})
	}
}

func TestKeyboardOpenAndMove(t *testing.T) {
	library := testLibrary()
	var opened string
	tt, v := mounted(t, CollectionProps{Library: &library, OnMove: library.Move, OnOpenFolder: func(id string) { opened = id }, OnOpenDocument: func(id string) { opened = id }})
	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyEnter)
	if opened != "files" {
		t.Fatalf("Enter on folder opened %q", opened)
	}
	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyEnter)
	if opened != "loose-draft" {
		t.Fatalf("Enter on document opened %q", opened)
	}
	tt.Key(0, mygo.KeySpace)
	tt.Key(0, mygo.KeyLeft)
	tt.Advance(90 * time.Millisecond)
	if v.held == nil || v.held.over.id != "files" || !v.keyboard {
		t.Fatalf("keyboard movement has no target: %+v", v.held)
	}
	tt.Key(0, mygo.KeyEnter)
	if len(library.Contents("files")) != 4 || !tt.Focused("春日手记") {
		t.Fatalf("keyboard drop: membership=%d folder focused=%v", len(library.Contents("files")), tt.Focused("春日手记"))
	}
}

func TestStandaloneFolderItemCount(t *testing.T) {
	for _, tc := range []struct {
		name      string
		documents []Document
		itemCount *int
		caption   string
	}{
		{"flat", []Document{{ID: "a", FolderID: "s"}, {ID: "b", FolderID: "s"}}, nil, "2 项"},
		{"one subfolder with two papers", []Document{{ID: "a", FolderID: "f"}, {ID: "b", FolderID: "f"}}, new(1), "1 项"},
		{"only empty subfolders", nil, new(2), "2 项"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := mygo.NewTester(func(c *mygo.Context) {
				FolderCard(c, FolderProps{Folder: Folder{ID: "s", Title: "Shelf"}, Documents: tc.documents, ItemCount: tc.itemCount})
			}, 240, 260)
			boxFor(t, tt, tc.caption)
			if a, ok := tt.AccessByRole(mygo.RoleButton, "Shelf"); !ok || a.Description != "文件夹，"+tc.caption {
				t.Fatalf("folder description = %q, want 文件夹，%s", a.Description, tc.caption)
			}
		})
	}
}

func TestLayoutResizeAndNilProps(t *testing.T) {
	lib := testLibrary()
	tt := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).FillWidth().Padding(12).Children(func() { Collection(c, CollectionProps{Library: &lib}) })
	}, 480, 650)
	a, b := boxFor(t, tt, "春日手记"), boxFor(t, tt, "新的一页")
	if b.Y != a.Y || b.X <= a.X {
		t.Fatalf("wide shelf placements: %+v %+v", a, b)
	}
	tt.SetSize(320, 800)
	a, b = boxFor(t, tt, "春日手记"), boxFor(t, tt, "新的一页")
	if b.Y <= a.Y || b.X != a.X || abs(a.W-296) > .01 {
		t.Fatalf("narrow shelf placements: %+v %+v", a, b)
	}
	if FolderCard(nil, FolderProps{}).Valid() || DocumentCard(nil, DocumentProps{}).Valid() || Collection(nil, CollectionProps{}).Valid() || MotionStudy(nil, CollectionProps{}, nil).Valid() {
		t.Fatal("nil context produced a mounted card")
	}
	var empty *Library
	if empty.Move("d", "f") || empty.Contents("") != nil || lib.Move("loose-draft", "missing") || lib.Move("page-a", "files") {
		t.Fatal("invalid membership change")
	}
}
