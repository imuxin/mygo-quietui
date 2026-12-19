package main

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

type missingTargetScene struct {
	frames []int
}

func (*missingTargetScene) mount() func() {
	return func() { mygo.Text("样例") }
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
	w := mygo.NewTester(func() {
		mygo.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			playback.controls(6)
			mygo.Show(playback.previewing, func() {
				stage := mygo.Column().Style(style.Width(48), style.Height(24))
				stage.Children(func() { playback.drawFrame(0, "样例") })
			})
		})
	}, 480, 80)
	registerGalleryTesterCleanup(t, w)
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

func TestMotionPlaybackReplayRunsReactiveScenes(t *testing.T) {
	cases := []struct {
		name     string
		scene    motionScene
		width    float32
		height   float32
		minWidth int
		last     int
	}{
		{"table-pins", editorScene{"table-pins", "表格选择与插入", "", 108, 456}, 640, 456, 360, 108},
		{"image", editorScene{"image", "图片选择与缩放", "", 92, 348}, 640, 348, 360, 92},
		{"link", readingScene{"link", "链接悬浮卡", "", 180}, 820, 320, 0, 180},
		{"viewer", readingScene{"viewer", "图片查看器", "", 104}, 820, 320, 0, 104},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			playback := newMotionPlayback(tc.scene)
			w := mygo.NewTesterWith(func() {
				mygo.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(8)).Children(func() {
					playback.controls(tc.last)
					mygo.Show(playback.previewing, func() {
						stage := mygo.Column().Style(style.Width(tc.width), style.Height(tc.height))
						stage.Children(func() { playback.drawFrame(tc.minWidth, tc.name) })
					})
				})
			}, tc.width+32, tc.height+80, mygo.TesterOptions{
				Now: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC),
			})
			registerGalleryTesterCleanup(t, w)
			w.SetScale(1)
			if err := w.Click("重播"); err != nil {
				t.Fatalf("click 重播: %v", err)
			}
			box, ok := w.Find(tc.name + "回放")
			if !ok || box.W <= 0 || box.H <= 0 {
				t.Fatalf("replay image missing or empty after click: ok=%v bounds=%+v", ok, box)
			}
			crop := func() []byte {
				img := w.Image()
				x0, y0 := max(0, int(box.X)), max(0, int(box.Y))
				x1, y1 := min(img.Bounds().Dx(), int(box.X+box.W)), min(img.Bounds().Dy(), int(box.Y+box.H))
				var out []byte
				for y := y0; y < y1; y++ {
					out = append(out, img.Pix[y*img.Stride+x0*4:y*img.Stride+x1*4]...)
				}
				return out
			}
			var prev []byte
			distinct := 0
			for step := 0; step <= tc.last+4; step++ {
				if step > 0 {
					w.Advance(1 * time.Millisecond)
				}
				for _, a := range w.AccessAll() {
					if a.Role == mygo.RoleAlert {
						t.Fatalf("alert at step %d: %q", step, a.Name)
					}
				}
				cur := crop()
				if prev == nil || !bytes.Equal(prev, cur) {
					distinct++
					prev = bytes.Clone(cur)
				}
			}
			if distinct < 8 {
				t.Fatalf("replay stayed frozen: only %d distinct stage frames across %d frames", distinct, tc.last)
			}
			if err := w.Click("重播"); err != nil {
				t.Fatalf("second click 重播: %v", err)
			}
			if sl, ok := w.AccessByRole(mygo.RoleSlider, "动效帧"); !ok || sl.Now != 0 {
				t.Fatalf("second replay did not reset to frame 0: ok=%v frame=%.0f", ok, sl.Now)
			}
		})
	}
}
