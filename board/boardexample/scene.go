// Package boardexample adapts the two editable scenes in Quiet's Chinese
// whiteboard guide (shared-mock/guides/src/zh/06-boards.xml and 06a-trip.excalidraw).
// The scene data and sample-photo.jpg come from the Quiet repository, MIT,
// copyright 2026 s1dashu. Bound text is carried on its enclosing shape.
package boardexample

import (
	_ "embed"
	"sync"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
)

// Guide is the inline diagram from the guide's document block.
func Guide() board.Scene {
	return board.Scene{
		{ID: "idea", Kind: board.Rectangle, Box: box(-380, -100, 180, 90), Text: "想法"},
		{ID: "plan", Kind: board.Ellipse, Box: box(0, -110, 180, 110), Text: "计划"},
		{ID: "link", Kind: board.Arrow, Box: box(-194, -55, 188, 0), Start: "idea", End: "plan"},
		{ID: "note", Kind: board.Sticky, Box: box(195, -225, 250, 250), Text: "零散的想法\n记在便签上"},
	}
}

// Trip is the standalone weekend-trip board, with its photo, four connected
// steps, three notes in the packing frame and the separate weather reminder.
func Trip() board.Scene {
	return board.Scene{
		{ID: "title", Kind: board.Text, Box: box(0, -60, 380, 35), Text: "山里的周末", FontSize: 28},
		{ID: "photo", Kind: board.Image, Box: box(0, 0, 900, 180), ImageKey: TripPhoto},
		{ID: "train", Kind: board.Rectangle, Box: box(0, 230, 180, 70), Text: "订火车票", Fill: s.Hex("#a5d8ff")},
		{ID: "pack", Kind: board.Rectangle, Box: box(240, 230, 180, 70), Text: "周五收拾行李", Fill: s.Hex("#b2f2bb")},
		{ID: "train-pack", Kind: board.Arrow, Box: box(184, 265, 52, 0), Start: "train", End: "pack"},
		{ID: "hike", Kind: board.Rectangle, Box: box(480, 230, 180, 70), Text: "徒步去湖边", Fill: s.Hex("#ffec99")},
		{ID: "pack-hike", Kind: board.Arrow, Box: box(424, 265, 52, 0), Start: "pack", End: "hike"},
		{ID: "dinner", Kind: board.Rectangle, Box: box(720, 230, 180, 70), Text: "在村里\n吃晚饭", Fill: s.Hex("#ffc9c9")},
		{ID: "hike-dinner", Kind: board.Arrow, Box: box(664, 265, 52, 0), Start: "hike", End: "dinner"},
		{ID: "coat", Kind: board.Sticky, Box: box(20, 400, 130, 130), Text: "雨衣", FontSize: 18, Fill: s.Hex("#a5d8ff"), FrameID: "packing"},
		{ID: "map", Kind: board.Sticky, Box: box(170, 400, 130, 130), Text: "地图和\n指南针", FontSize: 18, Fill: s.Hex("#b2f2bb"), FrameID: "packing"},
		{ID: "snacks", Kind: board.Sticky, Box: box(320, 400, 130, 130), Text: "零食", FontSize: 18, Fill: s.Hex("#ffd8a8"), FrameID: "packing"},
		{ID: "weather", Kind: board.Sticky, Box: box(560, 370, 200, 190), Text: "周五晚上\n看一下\n天气预报"},
		{ID: "packing", Kind: board.Frame, Box: box(0, 370, 480, 190), Text: "行李清单", Stroke: s.Hex("#bbb")},
	}
}

func box(x, y, w, h float32) mygo.Rect { return mygo.Rect{X: x, Y: y, W: w, H: h} }

// TripPhoto is the file reference from the source board.
const TripPhoto = ".assets/guides/sample-photo.jpg"

//go:embed sample-photo.jpg
var photoBytes []byte

var tripPhoto = sync.OnceValue(func() *mygo.Bitmap {
	photo, err := mygo.DecodeBitmap(photoBytes)
	if err != nil {
		panic(err)
	}
	return photo
})

// Image resolves an asset used by Trip. The decoded bitmap is shared by its previews.
func Image(key string) *mygo.Bitmap {
	if key == TripPhoto {
		return tripPhoto()
	}
	return nil
}
