package main

import mygo "github.com/egoist/mygo/ui"

// Each story is a live consumer of the public component packages.
type story struct {
	ID, Group, Title string
	Draw             func(*mygo.Context)
	documentTitle    func() string
	userCreated      bool
}

func (s story) title() string {
	if s.documentTitle != nil {
		return s.documentTitle()
	}
	return s.Title
}
