package document

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

type codeHistoryWindow struct {
	*mygo.Tester
	panes *mygo.Signal[int]
}

func historyWindow(t *testing.T, code *Code) *codeHistoryWindow {
	t.Helper()
	w := &codeHistoryWindow{panes: mygo.NewSignal(1)}
	block := New(code)
	w.Tester = guardTester(t, mygo.NewTester(func() {
		mygo.Dynamic(func() {
			n := w.panes.Get()
			mygo.Row().Key(n).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				for pane := range n {
					mygo.Column().Key(pane).Style(s.Width(400)).Children(func() { block.View() })
				}
			})
		})
	}, 800, 420))
	return w
}

func (w *codeHistoryWindow) field(t *testing.T, pane int, name string) mygo.AccessInfo {
	t.Helper()
	for _, n := range w.AccessAll() {
		if n.Name == name && !n.Offscreen && n.Bounds.W > 0 && int(n.Bounds.X)/400 == pane {
			return n
		}
	}
	t.Fatalf("pane %d has no visible %q", pane, name)
	return mygo.AccessInfo{}
}

func (w *codeHistoryWindow) edit(t *testing.T, pane int, name string) {
	t.Helper()
	r := w.field(t, pane, name).Bounds
	w.ClickAt(pt(r.X+.25, r.Y+8))
}

func (w *codeHistoryWindow) action(t *testing.T, pane int, name string) {
	t.Helper()
	caption := w.field(t, pane, "代码块名称").Bounds
	w.MoveTo(pt(caption.X+1, caption.Y+6))
	w.ClickAt(centerPt(w.field(t, pane, name).Bounds))
}

func TestCodeHistoryAcrossPanesAndRemounts(t *testing.T) {
	code := &Code{Source: "x", Caption: "doc", Language: "py"}
	w := historyWindow(t, code)
	check := func(source, caption, language string, wrap bool) {
		t.Helper()
		if code.Source != source || code.Caption != caption || code.Language != language || code.Wrap != wrap {
			t.Fatalf("model = (%q, %q, %q, %t), want (%q, %q, %q, %t)",
				code.Source, code.Caption, code.Language, code.Wrap, source, caption, language, wrap)
		}
		for pane := range w.panes.Peek() {
			if got := w.field(t, pane, "代码内容").Value; got != source {
				t.Fatalf("pane %d source = %q, want %q", pane, got, source)
			}
			if got := w.field(t, pane, "代码块名称").Value; got != caption {
				t.Fatalf("pane %d caption = %q, want %q", pane, got, caption)
			}
		}
	}
	w.edit(t, 0, "代码内容")
	w.Type("L")
	w.action(t, 0, "折叠代码块")
	w.edit(t, 0, "代码块名称")
	w.Command("selectAll")
	w.Type("renamed")
	w.Key(0, mygo.KeyDown) // Reveal the source and place its caret at the start.
	w.Type("X")
	w.Command("undo")
	check("Lx", "renamed", "py", false)
	w.Command("undo")
	check("Lx", "doc", "py", false)
	w.Command("undo")
	check("x", "doc", "py", false)
	w.Command("redo")
	w.panes.Set(2) // The single pane is unmounted, as when comparing appearances.
	w.Frame()
	w.edit(t, 1, "代码内容")
	w.Type("R")
	check("RLx", "doc", "py", false)
	w.edit(t, 0, "代码内容")
	w.Key(mygo.Cmd, mygo.KeyZ)
	check("Lx", "doc", "py", false)
	w.Command("redo")
	check("RLx", "doc", "py", false)

	w.edit(t, 0, "代码块名称")
	w.Type("l")
	w.edit(t, 1, "代码块名称")
	w.Type("r")
	w.action(t, 1, "自动换行")
	w.action(t, 1, "代码语言")
	w.Type("Rust")
	w.Command("undo") // The popover's search edits its own text.
	if n, ok := w.AccessByRole(mygo.RoleComboBox, "搜索语言"); !ok || n.Value != "" {
		t.Fatalf("search undo = %+v", n)
	}
	check("RLx", "rldoc", "py", true)
	w.Type("Rust")
	w.Key(0, mygo.KeyEnter)
	check("RLx", "rldoc", "Rust", true)
	w.Command("undo") // Language trigger still has focus.
	check("RLx", "rldoc", "py", true)
	w.Key(mygo.Cmd|mygo.Shift, mygo.KeyZ)
	check("RLx", "rldoc", "Rust", true)

	w.action(t, 0, "折叠代码块")
	w.action(t, 1, "展开代码块")
	w.panes.Set(0) // Leave the page and return to a new input.
	w.Frame()
	w.panes.Set(1)
	w.Frame()
	w.edit(t, 0, "代码块名称")
	w.Command("undo")
	check("RLx", "rldoc", "py", true)
	w.Command("undo")
	check("RLx", "rldoc", "py", false)
	w.Command("undo")
	check("RLx", "ldoc", "py", false)
	w.Key(mygo.Cmd, mygo.KeyZ)
	check("RLx", "doc", "py", false)
	w.Command("undo")
	check("Lx", "doc", "py", false)
	w.Key(mygo.Cmd, mygo.KeyZ)
	check("x", "doc", "py", false)
	w.Key(mygo.Cmd, mygo.KeyY)
	w.Command("redo")
	w.Key(mygo.Cmd|mygo.Shift, mygo.KeyZ)
	check("RLx", "ldoc", "py", false)
	w.edit(t, 0, "代码内容")
	w.Command("selectAll")
	w.Type("branch")
	w.Command("redo")
	check("branch", "ldoc", "py", false)
}

func TestCodeHistoryCaptionIntent(t *testing.T) {
	code := &Code{}
	w := historyWindow(t, code)
	prompt := func(want string) {
		t.Helper()
		w.ClickAt(pt(798, 400))
		for pane := range w.panes.Peek() {
			n := w.field(t, pane, "代码块名称")
			if n.Value != "" || n.Placeholder != want {
				t.Fatalf("pane %d caption = %q, placeholder = %q, want empty with %q", pane, n.Value, n.Placeholder, want)
			}
		}
	}
	prompt("代码块")
	w.edit(t, 0, "代码块名称")
	w.Type("名字")
	w.Command("selectAll")
	w.Key(0, mygo.KeyBackspace)
	prompt("请输入代码块名称")
	w.panes.Set(2)
	w.Frame()
	prompt("请输入代码块名称")
	w.edit(t, 1, "代码内容")
	w.Key(mygo.Cmd, mygo.KeyZ)
	if code.Caption != "名字" {
		t.Fatalf("undo clear = %q", code.Caption)
	}
	w.Command("undo")
	prompt("代码块")
	w.edit(t, 0, "代码块名称")
	w.Command("redo")
	w.Command("redo")
	prompt("请输入代码块名称")
}

func TestCodeHistoryCompositionAndHostValues(t *testing.T) {
	code := &Code{Source: "old"}
	w := historyWindow(t, code)
	w.panes.Set(2)
	w.Frame()
	w.edit(t, 1, "代码内容")
	w.Key(mygo.Cmd, mygo.KeyA)
	w.Compose("ni", 2)
	if code.Source != "old" || w.field(t, 0, "代码内容").Value != "old" {
		t.Fatal("composition published its unfinished selection replacement")
	}
	w.Key(0, mygo.KeyEnter)
	w.Type("你")
	if code.Source != "你" {
		t.Fatalf("composition committed %q", code.Source)
	}
	w.Command("undo")
	w.Command("copy")
	if code.Source != "old" || w.Clipboard() != "old" {
		t.Fatalf("undo composition restored value %q, selection %q", code.Source, w.Clipboard())
	}
	w.Key(mygo.Cmd|mygo.Shift, mygo.KeyZ)
	w.Type("好")
	if code.Source != "你好" {
		t.Fatalf("insertion after redo = %q", code.Source)
	}
	w.Command("selectAll")
	w.Compose("pin", 3)
	w.Compose("", 0)
	w.Command("copy")
	if code.Source != "你好" || w.Clipboard() != "你好" {
		t.Fatalf("canceled composition left value %q, selection %q", code.Source, w.Clipboard())
	}
	code.Source, code.Caption = "host text", "host title"
	code.syncHistory()
	w.Frame()
	for pane := range w.panes.Peek() {
		if w.field(t, pane, "代码内容").Value != code.Source || w.field(t, pane, "代码块名称").Value != code.Caption {
			t.Fatalf("pane %d missed host update", pane)
		}
	}
	w.Advance(time.Second) // A fresh caret placement, past the prior click's double-click interval.
	w.edit(t, 1, "代码内容")
	w.Type("A")
	w.Type("B")
	w.edit(t, 0, "代码内容")
	w.Command("undo")
	if code.Source != "host text" || code.Caption != "host title" {
		t.Fatalf("undo of consecutive typing = %q, %q", code.Source, code.Caption)
	}

	second := *code
	other := historyWindow(t, &second)
	other.edit(t, 0, "代码内容")
	other.Type("new ")
	w.Command("redo")
	if second.Source != "new host text" || code.Source != "ABhost text" {
		t.Fatalf("edits crossed Code models: %q, %q", code.Source, second.Source)
	}
}
