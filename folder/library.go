package folder

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
)

// Kind determines the first-page preview both on the desk and inside a folder.
type Kind uint8

const (
	Note Kind = iota
	Database
	Board
)

type Folder struct{ ID, Title string }

// Document supplies a first page. Image is its artwork, or a fitted board
// preview for Board. Lines and Rows remain usable without an image. Opened
// and Modified determine which descendant documents peek out of a folder.
type Document struct {
	ID, Title, FolderID       string
	Kind                      Kind
	Lines                     []string
	Rows                      [][2]string
	Image                     *mygo.Bitmap
	Opened, Modified, Created time.Time
	// Thumbnail paints the body below the title in the card's current theme,
	// for live previews such as board.State.Thumbnail. When supplied it owns
	// this area on both the document card and its folder's front sheet.
	Thumbnail func(*mygo.Painter, mygo.Rect, *token.Theme)
}

func (d Document) recent() time.Time {
	if d.Opened.After(d.Modified) {
		return d.Opened
	}
	return d.Modified
}

// Item identifies a card or row. Documents and folders have independent ID
// namespaces. The zero Item denotes the end of a level in Place.
type Item struct {
	ID       string
	IsFolder bool
}

// Library is caller-owned. A missing FolderParents entry places a folder at
// the root. Unplaced siblings keep their input order, folders then documents.
type Library struct {
	Folders       []Folder
	Documents     []Document
	FolderParents map[string]string
	order         map[Item]int
	folderDates   map[string]dates
}

type entry struct {
	Item
	title string
	doc   *Document
	dates dates
}

type tree map[string][]entry

func (l *Library) tree() tree {
	t := make(tree)
	if l == nil {
		return t
	}
	for _, f := range l.Folders {
		parent := l.FolderParents[f.ID]
		t[parent] = append(t[parent], entry{Item: Item{ID: f.ID, IsFolder: true}, title: f.Title, dates: l.folderDates[f.ID]})
	}
	for i := range l.Documents {
		d := &l.Documents[i]
		t[d.FolderID] = append(t[d.FolderID], entry{Item: Item{ID: d.ID}, title: d.Title, doc: d, dates: dates{opened: d.Opened, modified: d.Modified, created: d.Created}})
	}
	if len(l.order) != 0 {
		for _, level := range t {
			slices.SortStableFunc(level, func(a, b entry) int {
				// Stored ranks begin at one. New siblings follow the placed ones.
				return cmp.Compare(cmp.Or(l.order[a.Item], math.MaxInt), cmp.Or(l.order[b.Item], math.MaxInt))
			})
		}
	}
	return t
}

// papers returns up to three descendant documents by recency and the number
// of direct children, including folders. The last drop leads while present.
func (t tree) papers(folderID, front string) (pages []Document, itemCount int) {
	seen := make(map[string]bool)
	stack := []string{folderID}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[id] {
			continue
		}
		seen[id] = true
		for _, e := range t[id] {
			if e.IsFolder {
				stack = append(stack, e.ID)
				continue
			}
			pages = insertPaper(pages, *e.doc, front)
		}
	}
	return pages, len(t[folderID])
}

func insertPaper(pages []Document, doc Document, front string) []Document {
	for i, p := range pages {
		if doc.ID == front || (p.ID != front && doc.recent().After(p.recent())) {
			pages = slices.Insert(pages, i, doc)
			return pages[:min(3, len(pages))]
		}
	}
	if len(pages) < 3 {
		return append(pages, doc)
	}
	return pages
}

// LookupFolder returns a folder and its parent ID, or nil if absent.
// The returned pointer refers to the caller's current folder slice.
func (l *Library) LookupFolder(id string) (*Folder, string) {
	if l != nil && id != "" {
		for i := range l.Folders {
			if l.Folders[i].ID == id {
				return &l.Folders[i], l.FolderParents[id]
			}
		}
	}
	return nil, ""
}

// LookupDocument returns a document from the caller's current slice, or nil
// if absent. Use Place when changing its parent or sibling order.
func (l *Library) LookupDocument(id string) *Document {
	if l != nil && id != "" {
		for i := range l.Documents {
			if l.Documents[i].ID == id {
				return &l.Documents[i]
			}
		}
	}
	return nil
}

// AddFolder creates a folder at the root or under an existing parent. The
// folder ID must be nonempty and unused in the folder namespace.
func (l *Library) AddFolder(f Folder, parent string, at time.Time) bool {
	if l == nil || f.ID == "" {
		return false
	}
	if found, _ := l.LookupFolder(f.ID); found != nil {
		return false
	}
	if dest, _ := l.LookupFolder(parent); parent != "" && dest == nil {
		return false
	}
	l.Folders = append(l.Folders, f)
	l.setFolderParent(f.ID, parent)
	l.setFolderDates(f.ID, dates{created: at, modified: at})
	return true
}

func (l *Library) setFolderParent(id, parent string) {
	if l.FolderParents == nil {
		l.FolderParents = make(map[string]string)
	}
	l.FolderParents[id] = parent
}

func (l *Library) setFolderDates(id string, d dates) {
	if l.folderDates == nil {
		l.folderDates = make(map[string]dates)
	}
	l.folderDates[id] = d
}

// RenameFolder updates the title and modification time together.
func (l *Library) RenameFolder(id, title string, at time.Time) bool {
	f, _ := l.LookupFolder(id)
	if f == nil {
		return false
	}
	f.Title = title
	d := l.folderDates[id]
	d.modified = at
	l.setFolderDates(id, d)
	return true
}

// Visit records an opening and returns its previous effective visit time.
func (l *Library) Visit(item Item, at time.Time) time.Time {
	if item.IsFolder {
		if f, _ := l.LookupFolder(item.ID); f != nil {
			d := l.folderDates[item.ID]
			previous := d.visited()
			d.opened = at
			l.setFolderDates(item.ID, d)
			return previous
		}
	} else if d := l.LookupDocument(item.ID); d != nil {
		previous := dates{opened: d.Opened, modified: d.Modified}.visited()
		d.Opened = at
		return previous
	}
	return time.Time{}
}

// AddDocument appends a new document to its level. IDs must be nonempty and
// unique within the document namespace, and named parents must exist.
func (l *Library) AddDocument(d Document) bool {
	if l == nil || d.ID == "" || l.LookupDocument(d.ID) != nil {
		return false
	}
	if parent, _ := l.LookupFolder(d.FolderID); d.FolderID != "" && parent == nil {
		return false
	}
	l.Documents = append(l.Documents, d)
	return true
}

// Contents returns the direct documents in their manual order.
func (l *Library) Contents(parent string) []Document {
	var docs []Document
	for _, e := range l.tree()[parent] {
		if e.doc != nil {
			docs = append(docs, *e.doc)
		}
	}
	return docs
}

// Items returns the mixed manual order of one level, including its subfolders.
func (l *Library) Items(parent string) []Item {
	return l.OrderedItems(parent, Order{})
}

// OrderedItems returns siblings in the same order used by the folder page.
func (l *Library) OrderedItems(parent string, order Order) []Item {
	var items []Item
	for _, e := range order.level(l.tree()[parent]) {
		items = append(items, e.Item)
	}
	return items
}

func (l *Library) parent(item Item) (id string, ok bool) {
	if item.IsFolder {
		folder, parent := l.LookupFolder(item.ID)
		return parent, folder != nil
	}
	if doc := l.LookupDocument(item.ID); doc != nil {
		return doc.FolderID, true
	}
	return "", false
}

// CanPlace reports whether the item and destination exist and nesting the
// item there would keep a tree. An empty parent identifies the root.
func (l *Library) CanPlace(item Item, parent string) bool {
	if _, ok := l.parent(item); !ok {
		return false
	}
	if parent == "" {
		return true
	}
	if f, _ := l.LookupFolder(parent); f == nil {
		return false
	}
	if item.IsFolder {
		for hops := 0; parent != ""; hops++ {
			if parent == item.ID || hops > len(l.FolderParents) {
				return false
			}
			parent = l.FolderParents[parent]
		}
	}
	return true
}

// Place moves item into parent immediately before a sibling, or to the end
// for a zero before. A stale sibling, a cycle, or an unchanged position
// returns false without changing membership or order.
func (l *Library) Place(item Item, parent string, before Item) bool {
	if !l.CanPlace(item, parent) || before == item {
		return false
	}
	items := l.Items(parent)
	from, to := slices.Index(items, item), len(items)
	if before != (Item{}) {
		to = slices.Index(items, before)
		if to < 0 {
			return false
		}
	}
	if from >= 0 {
		if from < to {
			to--
		}
		if to == from {
			return false
		}
		items = slices.Delete(items, from, from+1)
	} else if item.IsFolder {
		l.setFolderParent(item.ID, parent)
	} else {
		l.LookupDocument(item.ID).FolderID = parent
	}
	if l.order == nil {
		l.order = make(map[Item]int)
	}
	for i, sibling := range slices.Insert(items, to, item) {
		l.order[sibling] = i + 1
	}
	return true
}

// Move is the original document-to-folder action for drop-only collections.
func (l *Library) Move(documentID, folderID string) bool {
	item := Item{ID: documentID}
	parent, ok := l.parent(item)
	return ok && folderID != "" && parent != folderID && l.Place(item, folderID, Item{})
}

// Remove deletes a document, or a folder with everything inside it, and
// returns the documents it deleted. An absent item changes nothing.
func (l *Library) Remove(item Item) []Document {
	if _, ok := l.parent(item); !ok {
		return nil
	}
	gone := map[Item]bool{item: true}
	if item.IsFolder {
		t := l.tree()
		for stack := []string{item.ID}; len(stack) > 0; {
			id := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, e := range t[id] {
				gone[e.Item] = true
				if e.IsFolder {
					stack = append(stack, e.ID)
				}
			}
		}
	}
	var removed []Document
	l.Documents = slices.DeleteFunc(l.Documents, func(d Document) bool {
		if gone[Item{ID: d.ID}] {
			removed = append(removed, d)
			return true
		}
		return false
	})
	l.Folders = slices.DeleteFunc(l.Folders, func(f Folder) bool { return gone[Item{ID: f.ID, IsFolder: true}] })
	for i := range gone {
		delete(l.order, i)
		if i.IsFolder {
			delete(l.FolderParents, i.ID)
			delete(l.folderDates, i.ID)
		}
	}
	return removed
}

func (l Library) clone() Library {
	return Library{Folders: slices.Clone(l.Folders), Documents: slices.Clone(l.Documents), FolderParents: maps.Clone(l.FolderParents), order: maps.Clone(l.order), folderDates: maps.Clone(l.folderDates)}
}
