package board

import (
	"encoding/json"

	s "github.com/egoist/mygo/style"
)

// MyGo colors distinguish no authored color from explicit transparent ink
// using private state. Preserve that distinction, including for old snapshots
// that only recorded RGBA. Board colors are stored in the author's light space.
type shapeJSON Shape
type storedShape struct {
	shapeJSON
	HasStroke bool `json:",omitempty"`
	HasFill   bool `json:",omitempty"`
}

func (e Shape) MarshalJSON() ([]byte, error) {
	return json.Marshal(storedShape{shapeJSON(e), e.Stroke.IsSet(), e.Fill.IsSet()})
}

func (e *Shape) UnmarshalJSON(data []byte) error {
	var saved storedShape
	if err := json.Unmarshal(data, &saved); err != nil {
		return err
	}
	*e = Shape(saved.shapeJSON)
	restore := func(c s.Color, has bool) s.Color {
		if !has && c.A == 0 {
			return s.Color{}
		}
		return s.RGBA(c.R, c.G, c.B, float32(c.A)/255)
	}
	e.Stroke = restore(e.Stroke, saved.HasStroke)
	e.Fill = restore(e.Fill, saved.HasFill)
	return nil
}
