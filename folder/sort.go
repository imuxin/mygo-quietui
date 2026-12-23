package folder

import (
	"cmp"
	"slices"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

type SortField uint8

const (
	SortManual SortField = iota
	SortVisited
	SortModified
	SortCreated
	SortTitle
	SortType
)

// Order applies to the displayed siblings. Its zero value uses the library's
// manual order. Automatic fields use that same order to break ties.
type Order struct {
	Field         SortField
	Descending    bool
	FoldersFirst  bool
	heldVisits    map[Item]time.Time
	scrollRequest int
	scrollSig     *mygo.Signal[int]
}

// SortBy picks a field. Picking the active automatic field reverses it.
func (o *Order) SortBy(field SortField) {
	if field != SortManual {
		if o.Field == field {
			o.Descending = !o.Descending
		} else {
			o.Descending = field != SortTitle && field != SortType
		}
	}
	o.Field = field
	o.scrollRequest++
	o.notifyScroll()
	o.RefreshVisits()
}

func (o *Order) setDirection(descending bool) {
	o.Descending = descending
	o.scrollRequest++
	o.notifyScroll()
}

func (o *Order) notifyScroll() {
	if o.scrollSig != nil {
		o.scrollSig.Set(o.scrollRequest)
	}
}

// HoldVisit keeps an opened item at its first visible visit time while this
// page is on screen. Library.Visit supplies the value just before opening.
func (o *Order) HoldVisit(item Item, previous time.Time) {
	if o.Field != SortVisited {
		return
	}
	if o.heldVisits == nil {
		o.heldVisits = make(map[Item]time.Time)
	}
	if _, held := o.heldVisits[item]; !held {
		o.heldVisits[item] = previous
	}
}

// RefreshVisits shows the latest visits when a folder page is shown again.
func (o *Order) RefreshVisits() { o.heldVisits = nil }

type dates struct{ opened, modified, created time.Time }

func (d dates) visited() time.Time {
	if d.opened.IsZero() {
		return d.modified
	}
	return d.opened
}

func (o Order) visited(e entry) time.Time {
	if at, held := o.heldVisits[e.Item]; held {
		return at
	}
	return e.dates.visited()
}

func (o Order) level(manual []entry) []entry {
	if o.Field == SortManual || len(manual) < 2 {
		return manual
	}
	level := slices.Clone(manual)
	slices.SortStableFunc(level, func(a, b entry) int {
		if o.FoldersFirst && a.IsFolder != b.IsFolder {
			if a.IsFolder {
				return -1
			}
			return 1
		}
		if o.Descending {
			a, b = b, a
		}
		switch o.Field {
		case SortType:
			kind := func(e entry) int {
				if e.doc == nil {
					return -1
				}
				return int(e.doc.Kind)
			}
			return cmp.Or(cmp.Compare(kind(a), kind(b)), cmp.Compare(a.title, b.title))
		case SortTitle:
			return cmp.Compare(a.title, b.title)
		case SortVisited:
			return o.visited(a).Compare(o.visited(b))
		case SortModified:
			return a.dates.modified.Compare(b.dates.modified)
		case SortCreated:
			return a.dates.created.Compare(b.dates.created)
		default:
			return 0
		}
	})
	return level
}
