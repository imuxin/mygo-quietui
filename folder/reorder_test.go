package folder

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestManualGridReorderAndNesting(t *testing.T) {
	lib := Library{Folders: []Folder{{"one", "One"}, {"two", "Two"}}, Documents: []Document{{ID: "n", Title: "Note"}}}
	var opened int
	tt, v := mounted(t, CollectionProps{Library: &lib, OnPlace: lib.Place, OnOpenFolder: func(string) { opened++ }})
	one, two := boxFor(t, tt, "One"), boxFor(t, tt, "Two")
	first, second, note := Item{ID: "one", IsFolder: true}, Item{ID: "two", IsFolder: true}, Item{ID: "n"}
	from, edge := pointOn(one, .5, .5), pointOn(two, .75, .5)
	tt.Press(from, 0)
	tt.MoveTo(edge)
	tt.Advance(32 * time.Millisecond)
	shift := boxFor(t, tt, "Two")
	if v.held == nil || v.held.gap != 1 || v.held.over.id != "" || !(one.X < shift.X && shift.X < two.X) {
		t.Fatalf("edge should open the next gap with a spring, got %v, %+v", shift, v.held)
	}
	// While the other tile slides, this point is in the empty pickup slot.
	// Repeated moves there cannot flip the gap or enter the sliding folder.
	for range 3 {
		tt.MoveTo(mygo.Point{X: two.X + two.W/2, Y: edge.Y})
		tt.Advance(48 * time.Millisecond)
		if v.held.gap != 1 || v.held.over.id != "" {
			t.Fatalf("moving tile changed hit testing: %+v", v.held)
		}
	}
	tt.Release(edge)
	if !slices.Equal(lib.Items(""), []Item{second, first, note}) || opened != 0 {
		t.Fatalf("reorder committed %v with %d opens", lib.Items(""), opened)
	}
	tt.Advance(time.Second)
	one, two = boxFor(t, tt, "One"), boxFor(t, tt, "Two")
	from, inside := pointOn(one, .4, .45), pointOn(two, .25, .5)
	tt.Press(from, 0)
	tt.MoveTo(inside)
	tt.Advance(400 * time.Millisecond)
	if v.held == nil || v.held.over.id != "two" || !v.held.chip() || abs(v.held.rect.rect().H-40) > .15 {
		t.Fatalf("folder chip did not find the inclusive center boundary: %+v", v.held)
	}
	tt.Release(inside)
	if !slices.Equal(lib.Items("two"), []Item{first}) || lib.Place(second, "one", Item{}) || lib.Place(first, "one", Item{}) || opened != 0 {
		t.Fatalf("folder nesting or cycle rejection failed, parents=%v opens=%d", lib.FolderParents, opened)
	}
	boxFor(t, tt, "1 项")
}

func TestListReorderAcrossGapCancelAndCommit(t *testing.T) {
	lib := Library{Folders: []Folder{{"a", "Folder A"}, {"b", "Folder B"}}, Documents: []Document{{ID: "a", Title: "Note A"}}}
	var open string
	tt, v := mounted(t, CollectionProps{Library: &lib, List: true, OnPlace: lib.Place, OnOpenFolder: func(id string) { open = id }, OnOpenDocument: func(id string) { open = "doc-" + id }})
	original := lib.Items("")
	first, doc := boxFor(t, tt, "Folder A"), boxFor(t, tt, "Note A")
	if doc.H != 56 || first.X != doc.X || first.Y >= doc.Y {
		t.Fatalf("unexpected row positions: %+v, %+v", first, doc)
	}
	from, edge := pointOn(doc, .5, .5), pointOn(first, .5, .12)
	tt.Press(from, 0)
	tt.MoveTo(edge)
	tt.Advance(90 * time.Millisecond)
	if v.held == nil || v.held.gap != 0 || v.held.over.id != "" || len(v.positions) == 0 {
		t.Fatalf("row failed to open preceding gap: %+v", v.held)
	}
	tt.CancelPress()
	tt.Advance(time.Second)
	if !slices.Equal(original, lib.Items("")) || v.held != nil || len(v.positions) != 0 || open != "" {
		t.Fatalf("cancel changed membership or left motion: %v, %+v", lib.Items(""), v)
	}
	tt.Press(from, 0)
	tt.MoveTo(edge)
	tt.Release(edge)
	tt.Advance(time.Second)
	if !slices.Equal(lib.Items(""), []Item{original[2], original[0], original[1]}) || boxFor(t, tt, "Note A").Y != first.Y {
		t.Fatalf("list manual order=%+v", lib.Items(""))
	}
	// Two namespaces may use the same ID. The folder takes the document.
	from, center := pointOn(boxFor(t, tt, "Note A"), .5, .5), pointOn(boxFor(t, tt, "Folder A"), .08, .55)
	tt.Press(from, 0)
	tt.MoveTo(center)
	tt.Release(center)
	if !slices.Equal(lib.Items("a"), []Item{original[2]}) || open != "" {
		t.Fatalf("row center failed to accept the note: %+v, open=%q", lib.Items("a"), open)
	}
	tt.Advance(time.Second)
	first = boxFor(t, tt, "Folder A")
	last := boxFor(t, tt, "Folder B")
	from = pointOn(first, .3, .5)
	blank := mygo.Point{X: from.X, Y: last.Y + last.H + 22}
	tt.Press(from, 0)
	tt.MoveTo(blank)
	tt.Release(blank)
	if !slices.Equal(lib.Items(""), []Item{original[1], original[0]}) {
		t.Fatalf("the visible space after the last row did not choose the final gap: %v", lib.Items(""))
	}
}

func TestFolderActionsAndParentNavigation(t *testing.T) {
	lib := Library{Folders: []Folder{{"s", "Shelf"}, {"f", "Folder"}}, FolderParents: map[string]string{"f": "s"}}
	current := mygo.NewSignal("")
	var chosen string
	var opens int
	tt := mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Width(320)).Children(func() {
			mygo.Show(func() bool { return current.Get() != "" }, func() {
				mygo.Button("Parent").OnClick(func() {
					current.Set(lib.FolderParents[current.Peek()])
				})
			})
			mygo.DynamicOn(current.Get, func(folderID string) {
				Collection(CollectionProps{Library: &lib, FolderID: folderID, OnPlace: lib.Place,
					OnOpenFolder: func(id string) { opens++; current.Set(id) },
					Actions: CardActions{NewDocument: func(parent string) {
						lib.Documents = append(lib.Documents, Document{ID: "new", FolderID: parent, Title: "New note"})
					}, Menu: func(item Item) []MenuAction {
						return []MenuAction{{"Use this folder", func() { chosen = item.ID }}}
					}},
				})
			})
		})
	}, 350, 520, mygo.TesterOptions{Now: time.Unix(1, 0)})
	guardTester(t, tt)
	tt.Frame()
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	hover := func(title string) {
		b := boxFor(t, tt, title)
		pt := pointOn(b, .5, .5)
		tt.MoveTo(pt)
		tt.Advance(500 * time.Millisecond)
	}
	boxFor(t, tt, "1 项") // Shelf contains the empty Folder.
	click("Shelf")
	boxFor(t, tt, "0 项")
	hover("Folder")
	click("在“Folder”中新建文档")
	boxFor(t, tt, "1 项")
	if opens != 1 || len(lib.Contents("f")) != 1 {
		t.Fatalf("plus opened its parent or failed to create: opens=%d, contents=%v", opens, lib.Contents("f"))
	}
	click("“Folder”的更多操作")
	click("Use this folder")
	if chosen != "f" || opens != 1 {
		t.Fatalf("menu chose %q, opens=%d", chosen, opens)
	}
	click("Folder")
	boxFor(t, tt, "New note")
	click("Parent")
	boxFor(t, tt, "Folder")
	click("Parent")
	boxFor(t, tt, "Shelf")
	if current.Peek() != "" || opens != 2 {
		t.Fatalf("wrong parent after two levels, current=%q, opens=%d", current.Peek(), opens)
	}
}

func TestManualPickupFromPausedStudy(t *testing.T) {
	lib := testLibrary()
	var player Playback
	player.Seek(Hover, 24)
	tt := studyTester(t, &player, &lib, preset.Light())
	from := pointOn(boxFor(t, tt, "新的一页"), .5, .5)
	before := pointOn(boxFor(t, tt, "春日手记"), .12, .55)
	tt.Press(from, 0)
	tt.MoveTo(before)
	tt.Release(before)
	if !player.live || !slices.Equal(player.library.Items(""), []Item{{ID: "loose-draft"}, {ID: "files", IsFolder: true}}) {
		t.Fatalf("first live pickup failed to reorder the study: %v", player.library.Items(""))
	}
	if got := lib.Items(""); len(got) != 2 || got[0].ID != "files" || len(lib.Contents("files")) != 3 {
		t.Fatalf("study gesture altered caller membership or order: %v", got)
	}
}

func TestFolderActionReveal(t *testing.T) {
	lib := testLibrary()
	colors := preset.Light().Clone()
	colors.Colors.Background = token.RGB(255, 0, 0)
	tt := mygo.NewTesterWith(func() {
		theme.Apply(colors)
		mygo.Column().Style(s.Position(s.Absolute), s.Left(26), s.Top(32), s.Width(424), s.Background(s.RGB(255, 255, 255))).Children(func() {
			Collection(CollectionProps{Library: &lib, OnPlace: lib.Place, Actions: CardActions{
				NewDocument: func(string) {}, Menu: func(item Item) []MenuAction {
					if item.IsFolder {
						return []MenuAction{{Label: "打开菜单项", Run: func() {}}}
					}
					return nil
				},
			}})
		})
	}, 490, 430, mygo.TesterOptions{Now: time.Unix(1, 0)})
	guardTester(t, tt)
	tt.Frame()
	// A red control over the neutral glass yields its opacity in R − G.
	reveal := func() int {
		r := boxFor(t, tt, "在“春日手记”中新建文档")
		color := tt.Image().RGBAAt(int(r.X+.25*r.W), int(r.Y+.31*r.H))
		return int(color.R) - int(color.G)
	}
	if got := reveal(); got > 2 {
		t.Fatalf("idle action visible: %d", got)
	}
	if _, ok := tt.Find("“新的一页”的更多操作"); ok {
		t.Fatal("empty document action provider produced a menu")
	}
	f := pointOn(boxFor(t, tt, "春日手记"), .5, .5)
	tt.MoveTo(f)
	tt.Advance(75 * time.Millisecond)
	if got := reveal(); got <= 10 || got >= 245 {
		t.Fatalf("hover did not partially reveal the control: %d", got)
	}
	tt.Advance(time.Second)
	if got := reveal(); got < 250 {
		t.Fatalf("fully open folder, opacity=%d", got)
	}
	if err := tt.Click("“春日手记”的更多操作"); err != nil {
		t.Fatal(err)
	}
	menu := boxFor(t, tt, "打开菜单项")
	tt.MoveTo(mygo.Point{X: menu.X + 4, Y: menu.Y + 5})
	tt.Advance(time.Second)
	if got := reveal(); got < 250 {
		t.Fatalf("menu lost its revealed neighbour: %d", got)
	}
	tt.Key(0, mygo.KeyEscape)
	doc := pointOn(boxFor(t, tt, "新的一页"), .5, .5)
	tt.Press(doc, 0)
	tt.MoveTo(f)
	tt.Advance(time.Second)
	if got := reveal(); got > 2 {
		t.Fatalf("carried page left the actions visible: %d", got)
	}
	tt.CancelPress()
}

func TestNewestDescendantPagesAndFrozenNearestGap(t *testing.T) {
	lib := Library{Folders: []Folder{{"s", "Shelf"}, {"f", "Folder"}}, FolderParents: map[string]string{"f": "s"}, Documents: []Document{
		{ID: "old", FolderID: "s", Opened: time.Unix(1, 0)}, {ID: "visited", FolderID: "f", Opened: time.Unix(20, 0)},
		{ID: "changed", FolderID: "f", Modified: time.Unix(15, 0)}, {ID: "third", FolderID: "f", Modified: time.Unix(5, 0)},
	}}
	pages, count := lib.tree().papers("s", "")
	if count != 2 {
		t.Fatalf("Shelf contains folder f and document old, got %d items", count)
	}
	if len(pages) != 3 || pages[0].ID != "visited" || pages[1].ID != "changed" || pages[2].ID != "third" {
		t.Fatalf("newest descendant papers = %v", pages)
	}
	pages, _ = lib.tree().papers("s", "old")
	if pages[0].ID != "old" || pages[1].ID != "visited" {
		t.Fatalf("last arrival did not lead the stack: %v", pages)
	}
	// Two tiles leave 24 DIPs between them. Release in that space just past
	// the first tile. Only the nearest tile's trailing edge should win.
	lib = Library{Folders: []Folder{{"one", "One"}, {"two", "Two"}}, Documents: []Document{{ID: "n", Title: "Note"}}}
	tt, _ := mounted(t, CollectionProps{Library: &lib, OnPlace: lib.Place})
	one, doc := boxFor(t, tt, "One"), boxFor(t, tt, "Note")
	from := pointOn(doc, .25, .04)
	tt.Press(from, 0)
	tt.MoveTo(mygo.Point{X: one.X + one.W + 4, Y: one.Y + 50})
	tt.Release(mygo.Point{X: one.X + one.W + 4, Y: one.Y + 50})
	if got := lib.Items(""); !slices.Equal(got, []Item{{ID: "one", IsFolder: true}, {ID: "n"}, {ID: "two", IsFolder: true}}) {
		t.Fatalf("release between cards failed to choose nearest slot: %v", got)
	}
}

func TestRemoveTakesFolderContents(t *testing.T) {
	lib := Library{Folders: []Folder{{"a", "A"}, {"b", "B"}, {"c", "C"}}, FolderParents: map[string]string{"b": "a"},
		Documents: []Document{{ID: "x", FolderID: "b"}, {ID: "y"}, {ID: "z", FolderID: "c"}}}
	lib.Place(Item{ID: "y"}, "", Item{ID: "a", IsFolder: true})
	removed := lib.Remove(Item{ID: "a", IsFolder: true})
	if len(removed) != 1 || removed[0].ID != "x" || len(lib.Folders) != 1 || lib.FolderParents["b"] != "" {
		t.Fatalf("removed %v, left %v and parents %v", removed, lib.Folders, lib.FolderParents)
	}
	if got := lib.Items(""); !slices.Equal(got, []Item{{ID: "y"}, {ID: "c", IsFolder: true}}) {
		t.Fatalf("root after removal = %v", got)
	}
	if lib.Remove(Item{ID: "a", IsFolder: true}) != nil || len(lib.Remove(Item{ID: "z"})) != 1 || lib.LookupDocument("z") != nil {
		t.Fatal("repeated or document removal misbehaved")
	}
}
