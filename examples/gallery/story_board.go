package main

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/theme"
)

func boardStories(guide, trip *board.State) []story {
	return []story{
		{ID: "board-canvas", Group: "画板", Title: "展开画板", Draw: func() {
			root := mygo.Column().Style(s.Width(s.Fill))
			root.Children(func() {
				board.Canvas(trip, board.Props{
					Label: "山里的周末", Height: 540, Image: boardexample.Image,
					ChooseImage: func() string { return boardexample.TripPhoto },
				})
			})
		}},
		{ID: "board-block", Group: "画板", Title: "文档内画板", Draw: func() {
			getTheme := theme.Bound()
			expanded := mygo.NewSignal(guide.Expanded)
			root := mygo.Column().Style(s.Width(s.Fill), s.Gap(14))
			root.Children(func() {
				mygo.Show(func() bool { return !expanded.Get() }, func() {
					mygo.Text("画板：图表与草图").Style(
						s.FontSize(24), s.FontWeight(600),
						s.TextColor(func() s.Color { return theme.Color(getTheme().Colors.Foreground) }),
					)
					mygo.Text("用方框和箭头理清计划，用便签记下零散的想法。双击画板继续编辑。").Style(
						s.FontSize(14),
						s.TextColor(func() s.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
					)
				})
				board.Block(guide, board.Props{
					Label:   "想法与计划",
					OnOpen:  func() { expanded.Set(true) },
					OnClose: func() { expanded.Set(false) },
				}).Key("guide-board")
			})
		}},
	}
}
