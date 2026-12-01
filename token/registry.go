package token

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Registry indexes shared, read-only themes by ID and by optional group and
// mode. Its zero value is ready for use. Keep a Registry by pointer after use.
type Registry struct {
	mu        sync.RWMutex
	byID      map[string]*Theme
	byVariant map[variant]*Theme
	ordered   []*Theme
}

type variant struct {
	group string
	mode  Mode
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry { return new(Registry) }

// Register adds t atomically. IDs and nonempty group/mode pairs are unique.
// Registration publishes the pointer as read-only. Clone it to make a variant.
func (r *Registry) Register(t *Theme) error {
	if t == nil || strings.TrimSpace(t.ID) == "" {
		return fmt.Errorf("theme ID is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.byID[t.ID]; exists {
		return fmt.Errorf("theme ID %q is already registered", t.ID)
	}
	v := variant{t.Group, t.Mode}
	if _, exists := r.byVariant[v]; exists {
		return fmt.Errorf("theme group %q already has a %q variant", t.Group, t.Mode)
	}
	if r.byID == nil {
		r.byID = make(map[string]*Theme)
		r.byVariant = make(map[variant]*Theme)
	}
	r.byID[t.ID] = t
	if t.Group != "" {
		r.byVariant[v] = t
	}
	r.ordered = append(r.ordered, t)
	return nil
}

// MustRegister registers t and panics on a duplicate or missing ID.
func (r *Registry) MustRegister(t *Theme) {
	if err := r.Register(t); err != nil {
		panic(err)
	}
}

// Get looks up a theme by ID.
func (r *Registry) Get(id string) (*Theme, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.byID[id]
	return t, ok
}

// ByGroupMode looks up the requested group variant.
func (r *Registry) ByGroupMode(group string, mode Mode) (*Theme, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.byVariant[variant{group, mode}]
	return t, ok
}

// List returns an independent slice of read-only themes in registration order.
func (r *Registry) List() []*Theme {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Clone(r.ordered)
}
