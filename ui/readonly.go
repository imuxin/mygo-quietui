package ui

import mygo "github.com/egoist/mygo/ui"

// ReadOnly is a live editing policy. A nil policy allows editing.
// Bind it to input and editing controls, never to the layout of the page.
type ReadOnly func() bool

func (r ReadOnly) Active() bool { return r != nil && r() }

// Lock disables an editing control without dimming the content it displays.
// Text fields should bind ReadOnly directly to keep selection and copy.
func (r ReadOnly) Lock(control mygo.Element) {
	if r != nil {
		control.DimDisabled(false).Disabled(r.Active)
	}
}

// Hide leaves the reserved space for an editing affordance intact. Changing
// modes affects painting and hit testing without invalidating measurements.
func (r ReadOnly) Hide(control mygo.Element) {
	if r == nil {
		return
	}
	control.IgnoreInput(r.Active).AccessHidden(r.Active).Style(mygo.LiveOpacity(func() float32 {
		if r.Active() {
			return 0
		}
		return 1
	}))
}
