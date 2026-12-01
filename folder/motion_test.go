package folder

import (
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

type sourceFrame struct {
	seq    Sequence
	n      int
	motion [13]float32
	sheets [3]paper
	flight int
	rect   [4]float32
}

func readSource(t *testing.T) []sourceFrame {
	t.Helper()
	file, err := os.Open("testdata/quiet-frames.csv.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	rows := csv.NewReader(reader)
	var frames []sourceFrame
	for {
		r, err := rows.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(r) != 35 {
			t.Fatalf("malformed Rust fixture row: %d fields", len(r))
		}
		number := func(i int) float32 {
			v, e := strconv.ParseFloat(r[i], 32)
			if e != nil {
				t.Fatal(e)
			}
			return float32(v)
		}
		f := sourceFrame{seq: Sequence(r[0]), n: int(number(1)), flight: int(number(30))}
		for i := range f.motion {
			f.motion[i] = number(2 + i)
		}
		for i := range f.sheets {
			j := 15 + i*5
			f.sheets[i] = paper{number(j), number(j + 1), number(j + 2), number(j + 3), number(j + 4)}
		}
		for i := range f.rect {
			f.rect[i] = number(31 + i)
		}
		frames = append(frames, f)
	}
	if len(frames) != 4*(LastFrame+1) {
		t.Fatalf("incomplete Rust fixture: %d frames", len(frames))
	}
	return frames
}

func testLibrary() Library {
	return Library{Folders: []Folder{{"files", "春日手记"}}, Documents: []Document{
		{ID: "page-a", FolderID: "files", Title: "湖边的清晨", Lines: []string{"从山脚出发，沿湖岸记录第一批候鸟。", "三月十五日，天气晴。"}},
		{ID: "page-b", FolderID: "files", Title: "田野访谈"}, {ID: "page-c", FolderID: "files", Title: "散步路线"},
		{ID: "loose-draft", Title: "新的一页", Lines: []string{"今天把路上遇见的植物写成一页。", "山茶开花了，等周末再来看。"}},
	}}
}

func TestQuietSourceFrames(t *testing.T) {
	grid := layoutIn(mygo.Rect{W: 424}, true)
	lib := testLibrary()
	var p Playback
	for _, expected := range readSource(t) {
		if expected.n == 0 {
			p = Playback{seq: expected.seq, source: &lib, library: testLibrary()}
		} else {
			p.simulate(grid, expected.n)
		}
		f := p.view.folder("files")
		pose := f.pose(grid.h)
		check := func(label string, a, b float32) {
			t.Helper()
			if abs(a-b) > .00035 {
				t.Fatalf("%s frame %d %s = %.8f, Rust %.8f", expected.seq, expected.n, label, a, b)
			}
		}
		actual := [...]float32{f.open.p, f.mouth.p, f.dip.p, f.open.v, f.mouth.v, f.dip.v, f.rise[0].p, f.rise[1].p, f.rise[2].p, pose.lift, pose.yl, pose.yr, pose.inset}
		for i, v := range actual {
			check(fmt.Sprintf("motion[%d]", i), v, expected.motion[i])
		}
		for i, ref := range expected.sheets {
			s := f.paper(i, grid.w, grid.h)
			for j, pair := range [][2]float32{{s.cx, ref.cx}, {s.cy, ref.cy}, {s.w, ref.w}, {s.h, ref.h}, {s.rot, ref.rot}} {
				check(fmt.Sprintf("sheet[%d][%d]", i, j), pair[0], pair[1])
			}
		}
		var flight int
		var rect [4]float32
		if d := p.view.held; d != nil && d.started {
			flight, rect = 1, d.rect.p
			if d.returning {
				flight = 2
			}
		} else if f.arrival != nil {
			flight, rect = 3, f.arrival.p
		}
		if flight != expected.flight {
			t.Fatalf("%s frame %d flight = %d, Rust %d", expected.seq, expected.n, flight, expected.flight)
		}
		for i, v := range rect {
			check(fmt.Sprintf("flight[%d]", i), v, expected.rect[i])
		}
	}
}

func TestPlaybackDisplayClockJitter(t *testing.T) {
	start := time.Unix(1, 0)
	p := Playback{seq: Drop, playing: true, at: start}
	jitter := 250 * time.Microsecond
	for want := 0; want <= LastFrame; want++ {
		elapsed := time.Duration(want) * time.Second / 60
		_, got, playing := p.FrameAt(start.Add(elapsed + jitter))
		if got != want || playing != (want < LastFrame) {
			t.Fatalf("refresh %d with jitter %s: frame %d, playing %t", want, jitter, got, playing)
		}
		jitter = -jitter
	}
}

func TestFrameCapAndSeeds(t *testing.T) {
	var c clock
	now := time.Unix(1, 0)
	if got := c.seconds(now); got != firstFrame {
		t.Fatalf("first dt = %g", got)
	}
	if got := c.seconds(now.Add(time.Second)); got != .032 {
		t.Fatalf("paused dt = %g", got)
	}
	if got := c.seconds(now.Add(time.Second)); got != 0 {
		t.Fatalf("duplicate pass dt = %g", got)
	}
	// rustc-hash 2.1.3, desktop FxHasher::default(), id.hash(&mut h).
	for s, want := range map[string]uint64{"": 13933120620573868840, "中": 9663916118129426440, "茶叶": 10820990760541826084, "loose-draft": 9934831355157183757, "a-long-document-id-for-hash": 11335340818224206401} {
		if got := paperSeed(s); got != want {
			t.Fatalf("seed(%q) = %d, Rust %d", s, got, want)
		}
	}
}
