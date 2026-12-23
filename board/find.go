package board

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// findPanel owns its search state for one mounted canvas, independently of
// the shared scene. Selecting a result moves only this camera.
func (v *viewState) findPanel() {
	mygo.Show(v.findOpen, func() {
		query := mygo.NewSignal("")
		matches := mygo.NewMemoFunc(func() []string {
			v.state.track()
			q := strings.ToLower(strings.TrimSpace(query.Get()))
			var ids []string
			if q != "" {
				for _, shape := range v.state.currentScene() {
					if strings.Contains(strings.ToLower(shape.Text), q) {
						ids = append(ids, shape.ID)
					}
				}
			}
			return ids
		}, slices.Equal)
		closePanel := func() { v.findOpen.Set(false); v.focusCanvas() }
		pick := func(id string) {
			scene := v.state.currentScene()
			if i := scene.index(id); i >= 0 {
				v.state.selectID(id)
				v.view.center = center(scene.bounds(scene[i]))
				v.syncCameraForEdit()
				v.repaintCanvas()
			}
		}
		step := func(delta int) {
			ids := matches.Peek()
			if len(ids) == 0 {
				return
			}
			i := slices.Index(ids, v.state.selectedID())
			if i < 0 && delta < 0 {
				i = 0
			}
			pick(ids[(i+len(ids)+delta)%len(ids)])
		}
		panel := ui.Card(func() {
			mygo.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Field(query, ui.FieldProps{Placeholder: locale.FindTextOnCanvas(), Size: ui.FieldSM}).OnTextKey(func(ev mygo.TextKey) bool {
					switch ev.Key {
					case mygo.KeyEscape:
						closePanel()
					case mygo.KeyEnter:
						if ev.Mods&mygo.Shift != 0 {
							step(-1)
						} else {
							step(1)
						}
					default:
						return false
					}
					return true
				}).AutoFocus().Style(s.Grow(1), s.MinWidth(0), s.Basis(0))
				ui.IconButton("chevron-up", locale.Previous()).OnClick(func() { step(-1) })
				ui.IconButton("chevron-down", locale.NextMatch()).OnClick(func() { step(1) })
				ui.IconButton("x", locale.CloseFind()).OnClick(closePanel)
			})
			mygo.Text(func() string {
				if query.Get() != "" && len(matches.Get()) == 0 {
					return locale.NoMatchesFound()
				}
				return locale.ResultsCount(len(matches.Get()))
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			ui.ScrollArea(nil, func() {
				mygo.For(matches.Get, func(id string) string { return id }, func(id string) {
					label := func() string {
						v.state.track()
						scene := v.state.currentScene()
						if i := scene.index(id); i >= 0 {
							return scene[i].Text
						}
						return ""
					}
					mygo.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Height(30), s.Radius(6), s.PaddingX(6), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(func() bool { v.state.track(); return v.state.selectedID() == id }, s.Background(s.Palette.SurfacePressed))).Children(func() {
						mygo.Text(label).Style(s.SingleLine(true), s.MinWidth(0))
					}).OnClick(func() { pick(id) })
				})
			}, ui.ScrollAreaProps{AriaLabel: locale.BoardSearchResults()}).Style(s.Width(s.Fill), s.Height(func() s.Length { return s.Px(float32(min(len(matches.Get()), 6) * 30)) }))
		})
		panel.Role(mygo.RoleGroup).Label(locale.FindOnBoard()).Style(s.Position(s.Absolute), s.Left(12), s.Top(58), s.Width(320), s.MaxWidth(s.Percent(94)), s.Padding(10), s.Gap(6), s.ZIndex(10), mygo.Animate(&mygo.Transition{Animation: mygo.Snappy, Opacity: true, Pose: true}), s.Enter(s.Opacity(0), s.Y(-5)))
	})
}
