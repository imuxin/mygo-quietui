package main

// Each story is a live consumer of the public component packages.
type story struct {
	ID, Group, Title string
	Draw             func()
	documentTitle    func() string
	userCreated      bool
	viewport         bool // provides its own scroll surface
}

func (s story) title() string {
	if s.documentTitle != nil {
		return s.documentTitle()
	}
	return s.Title
}
