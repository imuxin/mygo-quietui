package folder

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Sequence names the deterministic 60 Hz interactions in the motion study.
type Sequence string

const (
	Hover     Sequence = "hover"
	Drop      Sequence = "drop"
	Return    Sequence = "return"
	Reentry   Sequence = "reentry"
	LastFrame          = 120
)

// Playback is an instance-local controller for MotionStudy. Its zero value
// starts in live mode. A seek reconstructs the springs from the preceding
// frames, including velocity, grab location, membership and arrival.
type Playback struct {
	seq                              Sequence
	frame, drawn                     int
	playing, live, reset, configured bool
	at                               time.Time
	lastGrid                         layout
	source                           *Library
	library                          Library
	view                             deskView
	cmdRev                           *mygo.Signal[int]
	stateRev                         *mygo.Signal[int]
}

func (p *Playback) notifyCommand() {
	if p.cmdRev != nil {
		p.cmdRev.Update(func(n int) int { return n + 1 })
	}
	p.notifyState()
}

func (p *Playback) notifyState() {
	if p.stateRev != nil {
		p.stateRev.Update(func(n int) int { return n + 1 })
	}
}

func (p *Playback) trackState() {
	if p == nil {
		return
	}
	if p.stateRev == nil {
		p.stateRev = mygo.NewSignal(0)
	}
	p.stateRev.Get()
}

// Seek pauses at a frame of a sequence, clamped to [0, LastFrame].
func (p *Playback) Seek(seq Sequence, frame int) {
	if p == nil {
		return
	}
	if seq != Drop && seq != Return && seq != Reentry {
		seq = Hover
	}
	if p.seq != seq || p.live {
		p.reset = true
	}
	p.seq, p.frame = seq, max(0, min(LastFrame, frame))
	p.playing, p.live, p.configured = false, false, true
	p.notifyCommand()
}

// Replay runs the sequence from rest. Running to the end leaves it paused.
func (p *Playback) Replay(seq Sequence) {
	if p == nil {
		return
	}
	if seq != Drop && seq != Return && seq != Reentry {
		seq = Hover
	}
	p.seq, p.frame = seq, 0
	p.reset, p.playing, p.live, p.configured, p.at = true, true, false, true, time.Time{}
	p.notifyCommand()
}

// Live restores the supplied collection and enables ordinary hover and drag.
func (p *Playback) Live() {
	if p != nil {
		p.live, p.reset, p.playing, p.configured, p.frame = true, true, false, true, 0
		p.notifyCommand()
	}
}

func (p *Playback) frameState() (Sequence, int, bool) {
	if p == nil || p.seq == "" {
		return Hover, 0, false
	}
	return p.seq, p.frame, p.playing
}

// Frame returns the selected sequence, frame and whether playback is running.
func (p *Playback) Frame() (Sequence, int, bool) {
	p.trackState()
	return p.frameState()
}

func (p *Playback) frameAt(now time.Time) (Sequence, int, bool) {
	seq, frame, playing := p.frameState()
	if !playing || p.at.IsZero() {
		return seq, frame, playing
	}
	// A display refresh can arrive just before its nominal 60 Hz tick.
	// Select the nearest recorded pose so that jitter does not repeat a frame.
	const interval = time.Second / 60
	elapsed := max(0, now.Sub(p.at))
	frame = min(LastFrame, int(elapsed.Round(interval)/interval))
	return seq, frame, frame < LastFrame
}

// FrameAt reports the position at a window frame's clock time. Controls
// above MotionStudy use c.Now() to show the same frame that the study draws.
func (p *Playback) FrameAt(now time.Time) (Sequence, int, bool) {
	p.trackState()
	return p.frameAt(now)
}

// Contents returns the folder's direct documents as of the displayed frame or live gesture.
func (p *Playback) Contents(id string) []Document {
	if p == nil {
		return nil
	}
	return p.library.Contents(id)
}

// MotionStudy renders the same controlled collection using a private copy of
// its membership. Scripted gestures use the first folder and first loose
// document. Real presses can take over the animation at any frame.
func MotionStudy(props CollectionProps, p *Playback) mygo.Element {
	root := mygo.Box().Style(s.Width(s.Percent(100)), s.MaxWidth(496), s.AlignSelf(s.Start), s.NoShrink(true))
	if !root.Valid() || props.Library == nil {
		return root
	}
	if p == nil {
		p = &Playback{}
	}
	if p.source != props.Library {
		p.source, p.reset = props.Library, true
		if !p.configured {
			p.live, p.reset, p.playing, p.configured, p.frame = true, true, false, true, 0
		}
	}
	if p.seq == "" {
		p.seq = Hover
	}
	if p.cmdRev == nil {
		p.cmdRev = mygo.NewSignal(0)
	}
	if p.stateRev == nil {
		p.stateRev = mygo.NewSignal(0)
	}
	// The recorded pointer traces target the manual slots of the private library.
	props.Order = Order{}
	return p.view.mount(root, props, p)
}

func (p *Playback) takeControl() {
	if p != nil && !p.live {
		p.live, p.playing = true, false
		p.view.cancel()
		p.notifyState()
	}
}

func (p *Playback) prepare(grid layout, now time.Time) {
	if p.playing {
		if p.at.IsZero() {
			p.at = now
		}
		_, p.frame, p.playing = p.frameAt(now)
	}
	if p.reset || (!p.live && (p.drawn > p.frame || p.lastGrid != grid)) {
		p.library = p.source.clone()
		p.view.resetPhysics()
		p.drawn, p.reset = 0, false
	}
	p.lastGrid = grid
	if p.live {
		return
	}
	for p.drawn < p.frame {
		p.drawn++
		p.simulate(grid, p.drawn)
	}
}

func between(a, b float32, frame, start, end int) float32 {
	t := unit(float32(frame-start) / float32(end-start))
	return a + (b-a)*t
}

func pointOn(r mygo.Rect, x, y float32) mygo.Point { return mygo.Point{X: r.X + x*r.W, Y: r.Y + y*r.H} }

// A pointer trace expressed in fractions of the current tiles, so a narrow
// screen can run the same gesture vertically. Every event goes through the
// same arm, aim, release and frame functions as captured pointer input.
func (p *Playback) simulate(grid layout, n int) {
	root := p.source.Items("")
	folderIndex := slices.IndexFunc(root, func(item Item) bool { return item.IsFolder })
	docIndex := slices.IndexFunc(root, func(item Item) bool { return !item.IsFolder })
	if folderIndex < 0 {
		return
	}
	folder := root[folderIndex].ID
	view := &p.view
	fx := view.folder(folder)
	var hot string
	if p.seq == Hover {
		if n >= 8 && n < 56 {
			hot = folder
		}
		if n == 30 {
			fx.press()
		}
	} else if docIndex >= 0 {
		origin, dest := grid.slot(docIndex), grid.slot(folderIndex)
		from, to := pointOn(origin, .31, .67), pointOn(dest, .54, .50)
		invalid := pointOn(origin, .10, .83)
		if n == 8 {
			view.arm(root[docIndex], origin, from, nil, CollectionProps{})
		}
		if n >= 9 && n <= 53 {
			start, end, a, b := 8, 25, from, to
			if (p.seq == Reentry || p.seq == Return) && n >= 29 {
				start, end, a, b = 28, 37, to, invalid
			}
			if p.seq == Reentry && n >= 39 {
				start, end, a, b = 38, 48, invalid, to
			}
			at := mygo.Point{X: between(a.X, b.X, n, start, end), Y: between(a.Y, b.Y, n, start, end)}
			var over target
			if dest.Contains(at) {
				over = target{id: folder, box: dest}
			}
			view.aim(at, over)
			if n == 53 {
				view.release(CollectionProps{Library: &p.library, OnMove: p.library.Move})
			}
		}
		if n >= 53 && n < 76 && p.seq != Return {
			hot = folder
		}
	}
	dt := float32(1.0 / 60)
	if n == 1 {
		dt = firstFrame
	}
	view.frame(dt, hot, grid.w, grid.h)
}
