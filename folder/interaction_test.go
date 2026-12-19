package folder

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token/preset"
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

func mounted(t *testing.T, props CollectionProps) (*mygo.Tester, *deskView) {
	t.Helper()
	var state *deskView
	tt := mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Position(s.Absolute), s.Left(26), s.Top(32), s.Width(424)).Children(func() {
			_, state = mountCollection(props)
		})
	}, 490, 330, mygo.TesterOptions{Now: time.Unix(1, 0)})
	guardTester(t, tt)
	tt.Frame()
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
	tt.Press(grab, 0)
	tt.MoveTo(mygo.Point{X: grab.X - 4, Y: grab.Y})
	if v.held == nil || v.held.started {
		t.Fatal("a 4 DIP move started dragging")
	}
	tt.MoveTo(mygo.Point{X: grab.X - 6, Y: grab.Y})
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
	tt.MoveTo(dest)
	tt.Advance(80 * time.Millisecond)
	fx := v.folder("files")
	if v.held.over.id != "files" || fx.mouth.p <= .18 || fx.dip.p == 0 {
		t.Fatalf("folder has no mouth/entry response: %+v", fx)
	}
	before := fx.mouth.p
	tt.MoveTo(mygo.Point{X: doc.X + 12, Y: doc.Y + 80})
	tt.Advance(130 * time.Millisecond)
	if v.held.over.id != "" || fx.mouth.p >= before {
		t.Fatal("crossing a document failed to reverse the mouth")
	}
	tt.MoveTo(dest)
	tt.Advance(200 * time.Millisecond)
	ghost = v.held.rect.rect()
	expectX := dest.X - folder.X - d.grab.X*miniW
	expectX += (folder.W/2 - miniW/2 - expectX) * .45
	if abs(d.rect.target[0]-expectX) > .001 {
		t.Fatalf("mouth attraction = %v, want %v", d.rect.target[0], expectX)
	}
	tt.Release(dest)
	if moved != 1 || opened != 1 || v.held != nil || fx.front != "loose-draft" || fx.arrival == nil || len(library.Contents("files")) != 4 || len(library.Contents("")) != 0 {
		t.Fatalf("drop: moved=%d opened=%d held=%+v folder=%+v members=%v", moved, opened, v.held, fx, library.Contents("files"))
	}
	want := springAt(ghost)
	want.aim(fx.paper(0, folder.W, folder.H).bounds())
	want.step(.016)
	if got := fx.arrival.rect(); abs(got.X-want.rect().X) > .001 || abs(got.Y-want.rect().Y) > .001 {
		t.Fatalf("handoff jumped: ghost=%+v arrival=%+v want=%+v", ghost, got, want.rect())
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
			tt.Press(from, 0)
			tt.MoveTo(to)
			tt.Advance(200 * time.Millisecond)
			if scenario == "filtered" && v.held.over.id != "" {
				t.Fatal("filtered folder opened")
			}
			switch scenario {
			case "capture canceled":
				tt.CancelPress()
			case "escape":
				tt.Key(0, mygo.KeyEscape)
				tt.Release(from)
			case "miss":
				tt.Release(from)
			default:
				tt.Release(to)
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
			tt := mygo.NewTester(func() {
				FolderCard(FolderProps{Folder: Folder{ID: "s", Title: "Shelf"}, Documents: tc.documents, ItemCount: tc.itemCount})
			}, 240, 260)
			guardTester(t, tt)
			boxFor(t, tt, tc.caption)
			if a, ok := tt.AccessByRole(mygo.RoleButton, "Shelf"); !ok || a.Description != "文件夹，"+tc.caption {
				t.Fatalf("folder description = %q, want 文件夹，%s", a.Description, tc.caption)
			}
		})
	}
}

func TestLayoutResizeAndNilProps(t *testing.T) {
	lib := testLibrary()
	tt := mygo.NewTester(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Padding(12)).Children(func() { Collection(CollectionProps{Library: &lib}) })
	}, 480, 650)
	guardTester(t, tt)
	tt.Frame()
	a, b := boxFor(t, tt, "春日手记"), boxFor(t, tt, "新的一页")
	if b.Y != a.Y || b.X <= a.X {
		t.Fatalf("wide shelf placements: %+v %+v", a, b)
	}
	tt.Resize(320, 800)
	tt.Frame()
	a, b = boxFor(t, tt, "春日手记"), boxFor(t, tt, "新的一页")
	if b.Y <= a.Y || b.X != a.X || abs(a.W-296) > .01 {
		t.Fatalf("narrow shelf placements: %+v %+v", a, b)
	}
	emptyTT := mygo.NewTester(func() {
		mygo.Column().Children(func() {
			Collection(CollectionProps{})
			MotionStudy(CollectionProps{}, nil)
		})
	}, 320, 240)
	guardTester(t, emptyTT)
	if len(emptyTT.Texts()) != 0 {
		t.Fatalf("nil library rendered text: %v", emptyTT.Texts())
	}
	var empty *Library
	if empty.Move("d", "f") || empty.Contents("") != nil || lib.Move("loose-draft", "missing") || lib.Move("page-a", "files") {
		t.Fatal("invalid membership change")
	}
}

func TestPlaybackReplayStandaloneCardsAndReactiveHygiene(t *testing.T) {
	lib := testLibrary()
	var player Playback
	var openedFolder, openedDoc string
	var order Order
	tt := mygo.NewTesterWith(func() {
		theme.Apply(preset.Light())
		mygo.Column().Style(s.Width(440), s.Gap(12)).Children(func() {
			page := mygo.Column().Style(s.Width(s.Fill))
			order.TrackPage(page)
			page.Children(func() {
				MotionStudy(CollectionProps{Library: &lib}, &player)
				mygo.Row().Style(s.Gap(12)).Children(func() {
					theme.Scoped(preset.Dark()).Children(func() {
						FolderCard(FolderProps{
							Folder:    Folder{ID: "standalone-f", Title: "Standalone Folder"},
							Documents: lib.Contents("files"),
							OnOpen:    func(id string) { openedFolder = id },
						})
					})
					DocumentCard(DocumentProps{
						Document: lib.Documents[3],
						OnOpen:   func(id string) { openedDoc = id },
					})
				})
			})
		})
	}, 480, 720, mygo.TesterOptions{Now: time.Unix(1, 0)})
	guardTester(t, tt)
	tt.Frame()

	player.Replay(Drop)
	tt.Advance(2500 * time.Millisecond)
	seq, frame, playing := player.Frame()
	if seq != Drop || frame != LastFrame || playing || len(player.Contents("files")) != 4 {
		t.Fatalf("replay did not finish cleanly: seq=%s frame=%d playing=%v contents=%d", seq, frame, playing, len(player.Contents("files")))
	}
	if err := tt.Click("Standalone Folder"); err != nil || openedFolder != "standalone-f" {
		t.Fatalf("standalone folder click: err=%v opened=%q", err, openedFolder)
	}
	if err := tt.Click("新的一页"); err != nil || openedDoc != "loose-draft" {
		t.Fatalf("standalone document click: err=%v opened=%q", err, openedDoc)
	}
	order.SortBy(SortTitle)
	tt.Frame()
	if items := order.MenuItems(); len(items) < 8 {
		t.Fatalf("unexpected sort menu items: %d", len(items))
	}
}

func TestFolderCardActionHoverZeroBindingsAndLivePoseDrag(t *testing.T) {
	lib := testLibrary()
	look := preset.Light().Clone()
	look.Motion.TooltipDelay = 600 * time.Millisecond
	tt := mygo.NewTesterWith(func() {
		theme.Apply(look)
		mygo.Column().Style(s.Width(440), s.Padding(12)).Children(func() {
			Collection(CollectionProps{
				Library: &lib,
				Order:   Order{Field: SortManual},
				OnPlace: lib.Place,
				Actions: CardActions{
					NewDocument: func(string) {},
					Menu: func(Item) []MenuAction {
						return []MenuAction{{Label: "重命名", Run: func() {}}}
					},
				},
			})
		})
	}, 480, 420, mygo.TesterOptions{Now: time.Unix(1, 0)})
	guardTester(t, tt)
	tt.Frame()

	// Hover the folder card to reveal its action buttons and settle.
	folderBox, ok := tt.Find("春日手记")
	if !ok {
		t.Fatal("missing folder card 春日手记")
	}
	tt.MoveTo(mygo.Point{X: folderBox.X + folderBox.W/2, Y: folderBox.Y + folderBox.H/2})
	tt.Advance(600 * time.Millisecond)

	// Moving onto and off the revealed "+" button must run zero reactive bindings.
	plusBox, ok := tt.Find("在“春日手记”中新建文档")
	if !ok {
		t.Fatal("missing revealed new-document action button")
	}
	before := tt.Stats()
	tt.MoveTo(mygo.Point{X: plusBox.X + plusBox.W/2, Y: plusBox.Y + plusBox.H/2})
	tt.MoveTo(mygo.Point{X: folderBox.X + 20, Y: folderBox.Y + 20})
	after := tt.Stats()
	if dBind, dMade, dArr := after.Bindings-before.Bindings, after.Made-before.Made, after.Arranged-before.Arranged; dBind != 0 || dMade != 0 || dArr != 0 {
		t.Fatalf("hovering revealed folder action button ran bindings=%d made=%d arranged=%d, want 0", dBind, dMade, dArr)
	}

	// Dragging a document card must not rebuild nodes while moving the ghost.
	docBox, ok := tt.Find("新的一页")
	if !ok {
		t.Fatal("missing document card 新的一页")
	}
	start := mygo.Point{X: docBox.X + docBox.W/2, Y: docBox.Y + docBox.H/2}
	tt.Press(start, 0)
	tt.MoveTo(mygo.Point{X: start.X + 24, Y: start.Y + 12}) // arms drag + mounts ghost once
	before = tt.Stats()
	for i := 1; i <= 5; i++ {
		tt.MoveTo(mygo.Point{X: start.X + 24 + float32(i*6), Y: start.Y + 12 + float32(i*4)})
	}
	after = tt.Stats()
	if dMade := after.Made - before.Made; dMade != 0 {
		t.Fatalf("dragging ghost rebuilt %d nodes, want 0", dMade)
	}
	tt.Release(mygo.Point{X: start.X + 54, Y: start.Y + 32})
}
