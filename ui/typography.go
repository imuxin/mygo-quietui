package ui

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

// LabelProps selects the muted description style or the unavailable label treatment.
type LabelProps struct {
	Muted, Disabled bool
}

// Label can name a control through its LabelledBy method. A muted label wraps as a description.
func Label(text string, props ...LabelProps) mygo.Element {
	el := mygo.Text(text)
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	p := controlOption(props)
	el.Style(s.Dynamic(func() s.Attr {
		t := curTheme()
		if p.Muted {
			return s.Of(s.FontSize(t.Geo.Body), s.LineHeight(1.5), s.TextColor(theme.Color(t.Colors.MutedForeground)))
		}
		return s.Of(s.FontSize(t.Geo.Body), s.SingleLine(true), s.LineHeight(1), s.TextColor(theme.Color(t.Colors.Foreground)))
	}))
	if p.Disabled {
		el.Style(s.Opacity(0.5))
	}
	return el
}
