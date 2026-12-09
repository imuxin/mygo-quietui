package document

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

func TestLinkCardDwellFadeAndLeave(t *testing.T) {
	const url = "https://example.com/tide"
	runs := RichText{{Text: "查看"}, {Text: "潮", Marks: Marks{Link: url}}, {Text: "汐", Marks: Marks{Bold: true, Link: url}}}
	tt := mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(85, 18, 0)).Children(func() { runs.View() })
	}, 246, 220, mygo.TesterOptions{Now: time.Unix(100, 0)})
	point := func(label string) { tt.MoveTo(centerPt(bounds(t, tt, label))) }
	shown := func() bool { _, ok := tt.Find("链接预览"); return ok }
	point("潮汐")
	tt.Advance(800 * time.Millisecond)
	tt.MoveTo(pt(1, 215))
	tt.Advance(300 * time.Millisecond)
	if shown() {
		t.Fatal("leaving during dwell opened the card")
	}
	point("潮汐")
	// MyGo 1.0's Tester.MoveTo and Tester.Advance each end with Frame (+16ms):
	// 16ms (MoveTo) + 967ms + 16ms (Advance) = 999ms elapsed since hover.
	tt.Advance(967 * time.Millisecond)
	if shown() {
		t.Fatal("card appeared before the full one-second dwell")
	}
	tt.Advance(time.Millisecond)
	card := bounds(t, tt, "链接预览")
	if card.H != 40 || card.X < 0 || card.X+card.W > 246 || card.Y+card.H > bounds(t, tt, "潮汐").Y {
		t.Fatalf("narrow top-anchored card %v", card)
	}
	initial := region(tt.Image(), card)
	tt.Advance(75 * time.Millisecond)
	mid := region(tt.Image(), card)
	tt.Advance(90 * time.Millisecond)
	if bytes.Equal(initial, mid) || bytes.Equal(mid, region(tt.Image(), card)) {
		t.Fatal("the 150ms appearance did not paint an intermediate frame")
	}
	tt.MoveTo(pt(1, 215))
	tt.Advance(900 * time.Millisecond)
	point("更多链接操作")
	tt.Advance(350 * time.Millisecond)
	if !tt.HasText("复制原始网页链接") {
		t.Fatal("crossing into the card did not cancel departure and open More")
	}
	point("复制原始网页链接")
	tt.MoveTo(pt(1, 215))
	// 16ms (MoveTo) + 148ms + 16ms (Advance) = 180ms elapsed since leave.
	tt.Advance(148 * time.Millisecond)
	if !tt.HasText("复制原始网页链接") {
		t.Fatal("More closed before the 200ms grace period")
	}
	// +9ms + 16ms = 205ms elapsed since leave.
	tt.Advance(9 * time.Millisecond)
	if tt.HasText("复制原始网页链接") || !shown() {
		t.Fatal("More and the card did not keep their independent leave timers")
	}
	// +794ms + 16ms = 1015ms elapsed since leave.
	tt.Advance(794 * time.Millisecond)
	if shown() {
		t.Fatal("card remained after the full leave delay")
	}
	assertDocHygiene(t, tt)
}

func assertDocHygiene(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) != 0 {
		t.Fatalf("untracked signal reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) != 0 {
		t.Fatalf("writes in owned scope: %v", w)
	}
	if se := tt.StaticEffects(); len(se) != 0 {
		t.Fatalf("static effects: %v", se)
	}
	if sw := tt.StoreWrites(); len(sw) != 0 {
		t.Fatalf("store writes outside Update: %v", sw)
	}
}

func TestLinkCardSwitchWaitsForTheFinalTarget(t *testing.T) {
	var urls = []string{"https://example.com/tide", "https://example.com/wind", "https://example.com/swell"}
	tt := mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(76, 14, 0)).Children(func() {
			// A host may reconstruct styled literals on every frame.
			RichText{{Text: "潮汐", Marks: Marks{Link: urls[0]}}, {Text: "　"}, {Text: "风向", Marks: Marks{Link: urls[1]}}, {Text: "　"}, {Text: "涌浪", Marks: Marks{Link: urls[2]}}}.View()
		})
	}, 600, 220, mygo.TesterOptions{Now: time.Unix(100, 0)})
	tt.MoveTo(centerPt(bounds(t, tt, "潮汐")))
	tt.Advance(1100 * time.Millisecond)
	tt.MoveTo(centerPt(bounds(t, tt, "风向")))
	tt.Advance(700 * time.Millisecond)
	tt.MoveTo(centerPt(bounds(t, tt, "涌浪")))
	tt.Advance(700 * time.Millisecond)
	if !tt.HasText(urls[0]) || tt.HasText(urls[1]) || tt.HasText(urls[2]) {
		t.Fatalf("the first card vanished during a change of target: %v", tt.Texts())
	}
	tt.Advance(350 * time.Millisecond)
	if !tt.HasText(urls[2]) || tt.HasText(urls[0]) || tt.HasText(urls[1]) {
		t.Fatalf("expected one card on the final target: %v", tt.Texts())
	}
}

func TestLinkCardKeyboardEditsGroupedRunsAndCopies(t *testing.T) {
	const url = "https://example.com/original"
	runs := RichText{{Text: "海岸", Marks: Marks{Link: url}}, {Text: "资料", Marks: Marks{Link: url, Italic: true}}, {Text: "。"}}
	tt := mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 12, 0)).Children(func() { runs.View() })
	}, 400, 240, mygo.TesterOptions{Preferences: mygo.Preferences{ReduceMotion: true}})
	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyDown)
	if !tt.HasText("编辑链接") {
		t.Fatalf("keyboard did not open the native card: %v", tt.Texts())
	}
	click(t, tt, "更多链接操作")
	click(t, tt, "复制原始网页链接")
	if tt.Clipboard() != url {
		t.Fatalf("copied %q", tt.Clipboard())
	}
	click(t, tt, "编辑链接")
	if !tt.Focused("链接地址") {
		t.Fatal("link form did not focus its address")
	}
	tt.Command("selectAll")
	tt.Type("https://example.com/updated")
	tt.Key(0, mygo.KeyEnter)
	if runs[0].Marks.Link != "https://example.com/updated" || runs[1].Marks.Link != runs[0].Marks.Link || !runs[1].Marks.Italic || runs.String() != "海岸资料。" {
		t.Fatalf("edited grouped destinations %q and %q, text %q, visible controls %v", runs[0].Marks.Link, runs[1].Marks.Link, runs.String(), tt.Texts())
	}
	tt.Key(0, mygo.KeyDown)
	click(t, tt, "移除链接")
	if runs[0].Marks.Link != "" || runs[1].Marks.Link != "" || !runs[1].Marks.Italic || runs[2].Text != "。" {
		t.Fatalf("unlink did not preserve the runs: %+v", runs)
	}
	assertDocHygiene(t, tt)
}
