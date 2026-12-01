package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

// LabelProps selects the muted description style or the unavailable label treatment.
type LabelProps struct {
	Muted, Disabled bool
}

// Label can name a control through its LabelledBy method. A muted label wraps as a description.
func Label(c *mygo.Context, text string, props ...LabelProps) mygo.Element {
	el := mygo.Text(c, text)
	if !el.Valid() {
		return el
	}
	p, t := controlOption(props), theme.Current(c)
	el.FontSize(t.Geo.Body)
	if p.Muted {
		el.LineHeight(1.5).TextColor(theme.Color(t.Colors.MutedForeground))
	} else {
		el.SingleLine().LineHeight(1).TextColor(theme.Color(t.Colors.Foreground))
	}
	if p.Disabled {
		el.Opacity(0.5)
	}
	return el
}
