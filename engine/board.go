package engine

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
)

type binding struct{ ElementID string }
type element struct {
	StrokeWidth, Angle     float32
	Roughness              *float32
	Roundness              json.RawMessage
	StrokeStyle, FillStyle string
	Pressures              []float32
	SimulatePressure       bool
	StrokeOptions          struct {
		Variability string
		Streamline  *float32
	}
	ID, Text, OriginalText, Name, StrokeColor, BackgroundColor, FrameID, FileID string
	Type                                                                        board.Kind
	X, Y, Width, Height, FontSize                                               float32
	Points                                                                      [][2]float32
	StartBinding, EndBinding                                                    binding
	IsDeleted                                                                   bool
	Opacity                                                                     *float32
}

func readBoard(data []byte) (*board.State, map[string]*mygo.Bitmap, error) {
	var file struct {
		Elements []element
		Files    map[string]struct{ DataURL string }
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, nil, err
	}
	if file.Elements == nil {
		return nil, nil, errors.New("missing Excalidraw elements")
	}
	var scene board.Scene
	for _, el := range file.Elements {
		if el.IsDeleted {
			continue
		}
		switch el.Type {
		case board.Rectangle, board.Ellipse, board.Diamond, board.Line, board.Arrow, board.Freehand, board.Text, board.Image, board.Frame, board.Sticky:
		case "embeddable", "iframe":
			el.Type = board.Rectangle
		default:
			continue
		}
		color := func(raw string) s.Color {
			if raw == "transparent" {
				return s.Transparent
			}
			c, _ := s.ParseHex(raw)
			if el.Opacity != nil && c.IsSet() {
				c = c.Alpha(min(1, max(0, *el.Opacity/100)))
			}
			return c
		}
		shape := board.Shape{ID: el.ID, Kind: el.Type, Box: mygo.Rect{X: el.X, Y: el.Y, W: el.Width, H: el.Height}, Text: el.Text, FontSize: el.FontSize, Stroke: color(el.StrokeColor), Fill: color(el.BackgroundColor), Start: el.StartBinding.ElementID, End: el.EndBinding.ElementID, FrameID: el.FrameID, ImageKey: el.FileID}
		shape.Angle = el.Angle
		shape.Pen = board.Pen{Width: el.StrokeWidth, Style: el.StrokeStyle, FillStyle: el.FillStyle, Constant: el.StrokeOptions.Variability == "constant", Square: len(el.Roundness) == 0 || string(el.Roundness) == "null"}
		if el.Roughness != nil {
			shape.Pen.Precise = *el.Roughness == 0
			shape.Pen.Roughness = *el.Roughness
		}
		if el.StrokeOptions.Streamline != nil {
			shape.Pen.Streamline = *el.StrokeOptions.Streamline
			shape.Pen.Raw = shape.Pen.Streamline == 0
		}
		if !el.SimulatePressure {
			shape.Pressures = el.Pressures
		}
		if shape.Text == "" {
			shape.Text = el.OriginalText
		}
		if el.Type == board.Frame {
			shape.Text = el.Name
		}
		for _, p := range el.Points {
			shape.Points = append(shape.Points, mygo.Point{X: p[0], Y: p[1]})
		}
		scene = append(scene, shape)
	}
	images := map[string]*mygo.Bitmap{}
	for id, file := range file.Files {
		if _, encoded, ok := strings.Cut(file.DataURL, ";base64,"); ok {
			if b, err := base64.StdEncoding.DecodeString(encoded); err == nil {
				images[id], _ = mygo.DecodeBitmap(b)
			}
		}
	}
	return board.NewState(scene), images, nil
}
