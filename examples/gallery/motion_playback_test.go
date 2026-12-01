package main

import (
	"slices"
	"testing"

	mygo "github.com/egoist/mygo/ui"
)

type missingTargetScene struct {
	frames []int
}

func (*missingTargetScene) mount() func(*mygo.Context) {
	return func(c *mygo.Context) { mygo.Text(c, "样例") }
}

func (s *missingTargetScene) input(w *motionInput, frame int) error {
	s.frames = append(s.frames, frame)
	if frame == 3 {
		return w.hover("缺少的手柄")
	}
	return nil
}

func TestMotionPlaybackSeek(t *testing.T) {
	scene := new(missingTargetScene)
	playback := newMotionPlayback(scene)
	w := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).Fill().Children(func() {
			if playback.controls(c, 6) {
				stage := mygo.Column(c).Size(48, 24)
				stage.Children(func() { playback.drawFrame(c, stage, 0, "样例") })
			}
		})
	}, 480, 80)
	w.SetScale(.5)
	click := func(label string) {
		t.Helper()
		if err := w.Click(label); err != nil {
			t.Fatal(err)
		}
	}

	click("下一帧")
	click("继续")
	if slider, ok := w.AccessByRole(mygo.RoleSlider, "动效帧"); !ok || slider.Now != 1 {
		t.Fatalf("continuing before time advanced selected frame %.0f, want 1", slider.Now)
	}
	click("暂停")
	click("动效帧")
	w.Key(0, mygo.KeyEnd)
	w.Frame()
	if _, ok := w.AccessByRole(mygo.RoleAlert, "第 3 帧回放失败 · 没有找到「缺少的手柄」"); !ok {
		t.Fatal("seeking past the failed input lost the frame or the missing target")
	}
	if !slices.Equal(scene.frames, []int{1, 2, 3}) {
		t.Fatalf("repainting or seeking past the error reran input: %v", scene.frames)
	}

	w.Key(0, mygo.KeyHome)
	click("下一帧")
	if _, ok := w.AccessByRole(mygo.RoleImage, "样例回放"); !ok || !slices.Equal(scene.frames, []int{1, 2, 3, 1}) {
		t.Fatalf("rewinding did not recover the recording: %v", scene.frames)
	}
}
