package document

import (
	"bytes"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

func TestLinkCardDwellFadeAndLeave(t *testing.T) {
	const url = "https://example.com/tide"
	runs := RichText{{Text: "查看"}, {Text: "潮", Marks: Marks{Link: url}}, {Text: "汐", Marks: Marks{Bold: true, Link: url}}}
	tt := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Fill().Padding(85, 18, 0).Children(func() { runs.View(c) })
	}, 246, 220, mygo.TesterOptions{Now: time.Unix(100, 0)})
	point := func(label string) { tt.Move(center(bounds(t, tt, label))) }
	shown := func() bool { _, ok := tt.Find("链接预览"); return ok }
	point("潮汐")
	tt.Advance(800 * time.Millisecond)
	tt.Move(1, 215)
	tt.Advance(300 * time.Millisecond)
	if shown() {
		t.Fatal("leaving during dwell opened the card")
	}
	point("潮汐")
	tt.Advance(999 * time.Millisecond)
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
	tt.Move(1, 215)
	tt.Advance(900 * time.Millisecond)
	point("更多链接操作")
	tt.Advance(350 * time.Millisecond)
	if !tt.HasText("复制原始网页链接") {
		t.Fatal("crossing into the card did not cancel departure and open More")
	}
	point("复制原始网页链接")
	tt.Move(1, 215)
	tt.Advance(180 * time.Millisecond)
	if !tt.HasText("复制原始网页链接") {
		t.Fatal("More closed before the 200ms grace period")
	}
	tt.Advance(25 * time.Millisecond)
	if tt.HasText("复制原始网页链接") || !shown() {
		t.Fatal("More and the card did not keep their independent leave timers")
	}
	tt.Advance(810 * time.Millisecond)
	if shown() {
		t.Fatal("card remained after the full leave delay")
	}
}

func TestLinkCardSwitchWaitsForTheFinalTarget(t *testing.T) {
	var urls = []string{"https://example.com/tide", "https://example.com/wind", "https://example.com/swell"}
	tt := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Fill().Padding(76, 14, 0).Children(func() {
			// A host may reconstruct styled literals on every frame.
			RichText{{Text: "潮汐", Marks: Marks{Link: urls[0]}}, {Text: "　"}, {Text: "风向", Marks: Marks{Link: urls[1]}}, {Text: "　"}, {Text: "涌浪", Marks: Marks{Link: urls[2]}}}.View(c)
		})
	}, 600, 220, mygo.TesterOptions{Now: time.Unix(100, 0)})
	tt.Move(center(bounds(t, tt, "潮汐")))
	tt.Advance(1100 * time.Millisecond)
	tt.Move(center(bounds(t, tt, "风向")))
	tt.Advance(700 * time.Millisecond)
	tt.Move(center(bounds(t, tt, "涌浪")))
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
	tt := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Fill().Padding(48, 12, 0).Children(func() { runs.View(c) })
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
}
