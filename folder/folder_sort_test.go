package folder

import (
	"slices"
	"testing"
	"time"
)

func TestFolderSortAndManualOrder(t *testing.T) {
	at := func(n int64) time.Time { return time.Unix(n, 0) }
	var lib Library
	f := Item{ID: "f", IsFolder: true}
	z, a := Item{ID: "z"}, Item{ID: "a"}
	if !lib.AddFolder(Folder{ID: f.ID, Title: "Middle"}, "", at(20)) ||
		!lib.AddDocument(Document{ID: z.ID, Title: "Zulu", Created: at(40), Modified: at(30), Opened: at(5)}) ||
		!lib.AddDocument(Document{ID: a.ID, Title: "Alpha", Created: at(10), Modified: at(30)}) ||
		!lib.Place(z, "", f) {
		t.Fatal("could not build the mixed manual order")
	}
	var order Order
	check := func(want ...Item) {
		t.Helper()
		var got []Item
		for _, e := range order.level(lib.tree()[""]) {
			got = append(got, e.Item)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("field %v descending %t folders first %t: got %v, want %v", order.Field, order.Descending, order.FoldersFirst, got, want)
		}
	}
	check(z, f, a)
	order.SortBy(SortModified)
	check(z, a, f) // Equal times keep Zulu before Alpha in both directions.
	order.SortBy(SortModified)
	check(f, z, a)
	order.SortBy(SortCreated)
	check(z, f, a)
	order.SortBy(SortCreated)
	check(a, f, z)
	order.SortBy(SortVisited)
	check(a, f, z) // Zulu was opened before it was modified, Alpha was never opened.
	order.HoldVisit(z, lib.Visit(z, at(80)))
	order.HoldVisit(z, lib.Visit(z, at(90)))
	check(a, f, z)
	order.RefreshVisits()
	check(z, a, f)
	order.SortBy(SortVisited)
	check(f, a, z)
	order.SortBy(SortTitle)
	check(a, f, z)
	order.SortBy(SortTitle)
	check(z, f, a)
	order.FoldersFirst = true
	check(f, z, a)
	order.SortBy(SortManual)
	check(z, f, a)
	if !lib.AddFolder(Folder{ID: "new", Title: "New"}, "", at(100)) {
		t.Fatal("failed to add a folder after manual placement")
	}
	check(z, f, a, Item{ID: "new", IsFolder: true})
}

func TestAddFolderAndUnorderedPreviews(t *testing.T) {
	var lib Library
	var at time.Time
	parent, nested := Folder{ID: "s", Title: "Shelf"}, Folder{ID: "n", Title: "Nested"}
	if (*Library)(nil).AddFolder(parent, "", at) || lib.AddFolder(nested, "missing", at) || lib.AddFolder(Folder{}, "", at) || len(lib.Folders) != 0 {
		t.Fatal("invalid creation changed the library")
	}
	if !lib.AddFolder(parent, "", at) || !lib.AddFolder(nested, parent.ID, at) || lib.AddFolder(nested, "", at) {
		t.Fatal("invalid root, nested or duplicate folder result")
	}
	if _, id := lib.LookupFolder(nested.ID); id != parent.ID {
		t.Fatalf("nested folder parent = %q", id)
	}
	lib.AddDocument(Document{ID: "n", Title: "Zulu", FolderID: nested.ID}) // Independent ID namespace.
	lib.AddDocument(Document{ID: "a", Title: "Alpha", FolderID: nested.ID})
	tree := lib.tree()
	order := Order{Field: SortTitle}
	level := order.level(tree[nested.ID])
	pages, count := tree.papers(parent.ID, "")
	if len(level) != 2 || level[0].ID != "a" || count != 1 || len(pages) != 2 || pages[0].ID != "n" {
		t.Fatalf("sorted child list %v, descendant papers %v, direct count %d", level, pages, count)
	}
}
