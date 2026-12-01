package main

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/theme"
)

func boardStories(guide, trip *board.State) []story {
	return []story{
		{ID: "board-canvas", Group: "画板", Title: "展开画板", Draw: func(c *mygo.Context) {
			root := mygo.Column(c).FillWidth()
			root.Children(func() {
				board.Canvas(c, trip, board.Props{
					Label: "山里的周末", Height: 540, Image: boardexample.Image,
					ChooseImage: func() string { return boardexample.TripPhoto },
				})
			})
		}},
		{ID: "board-block", Group: "画板", Title: "文档内画板", Draw: func(c *mygo.Context) {
			root := mygo.Column(c).FillWidth().Gap(14)
			root.Children(func() {
				if !guide.Expanded {
					colors := theme.Current(c).Colors
					mygo.Text(c, "画板：图表与草图").FontSize(24).FontWeight(600).TextColor(theme.Color(colors.Foreground))
					mygo.Text(c, "用方框和箭头理清计划，用便签记下零散的想法。双击画板继续编辑。").FontSize(14).TextColor(theme.Color(colors.MutedForeground))
				}
				board.Block(c.Key("guide-board"), guide, board.Props{Label: "想法与计划"})
			})
		}},
	}
}
