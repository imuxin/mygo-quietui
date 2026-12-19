package document

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestCodeLanguageNames(t *testing.T) {
	for input, want := range map[string]string{
		"\t": "Plain Text", "plaintext": "Plain Text", "pYThOn": "Python", "c++": "C++",
		"cSharp": "C#", "zsh": "Bash", "shell": "Shell", "open_gl shading-language": "OpenGL Shading Language",
		"vB": "Visual Basic", "ProtoBuf": "ProtoBuf", "jinja": "Jinja", " My-DSL++ ": " My-DSL++ ", "---": "---",
	} {
		if got := codeLanguageName(input); got != want {
			t.Errorf("codeLanguageName(%q) = %q, want %q", input, got, want)
		}
	}
	menu := documentLanguages().matches("", "Plain Text")
	for _, lang := range editor.Languages() {
		name := codeLanguageName(strings.ToLower(lang.Name))
		if !strings.EqualFold(name, lang.Name) || !slices.Contains(menu, name) {
			t.Errorf("MyGo language %q is missing from the picker", lang.Name)
		}
	}
	if got := documentLanguages().matches("jinja", "Plain Text"); !slices.Equal(got, []string{"Jinja", "Django"}) {
		t.Errorf("jinja matches = %q", got)
	}
}

func TestCodeLanguagePicker(t *testing.T) {
	const custom = " My-DSL++ "
	open := mygo.NewSignal(false)
	other := mygo.NewSignal("")
	top := mygo.NewSignal(float32(12))
	value := custom
	valueRev := mygo.NewSignal(0)
	tt := guardTester(t, mygo.NewTester(func() {
		mygo.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Gap(40), s.Align(s.Start),
			s.Dynamic(func() s.Attr { return s.Padding(top.Get(), 12, 12) }),
		).Children(func() {
			block := mygo.Column().Style(s.Width(250), s.Height(32), s.Overflow(s.Clip))
			block.Children(func() {
				trigger := mygo.ButtonBase().Style(s.Height(22), s.Width(90)).Label("语言按钮")
				trigger.Children(func() {
					mygo.Text(func() string {
						valueRev.Get()
						return codeLanguageName(value)
					})
				})
				trigger.OnClick(func() {
					open.Set(!open.Peek())
				})
				codeLanguagePicker(block, trigger, open, &value, func() {
					valueRev.Set(valueRev.Peek() + 1)
				})
			})
			mygo.TextInputBase(other).Style(s.Width(150), s.Height(28)).Label("另一面板")
		})
	}, 620, 420))

	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyEnter)
	panel := bounds(t, tt, "代码语言")
	button := bounds(t, tt, "语言按钮")
	if !open.Peek() || !tt.Focused("搜索语言") || panel.X != button.X || panel.Y != button.Y+button.H+4 || panel.W != 240 || bounds(t, tt, "语言列表").H != 288 {
		t.Fatalf("open=%v, search focus=%v, button=%+v, panel=%+v", open.Peek(), tt.Focused("搜索语言"), button, panel)
	}
	tt.MoveTo(pt(590, 395))
	tt.Key(0, mygo.KeyUp) // wrap from Plain Text to the raw custom name
	choice, ok := tt.AccessByRole(mygo.RoleListItem, custom)
	if !ok || !choice.Selected || !choice.Focused || choice.Bounds.H != 32 {
		t.Fatalf("custom option after wrapping and scrolling = %+v", choice)
	}
	tt.Key(0, mygo.KeyEnter)
	if open.Peek() || value != custom || !tt.Focused("语言按钮") {
		t.Fatalf("choosing the custom value left open=%v, value=%q", open.Peek(), value)
	}

	click(t, tt, "语言按钮")
	tt.Type("zz-no-language")
	tt.Key(0, mygo.KeyEnter)
	if !open.Peek() || value != custom || !tt.HasText("无匹配结果") {
		t.Fatalf("empty search submitted open=%v, value=%q", open.Peek(), value)
	}
	tt.Key(0, mygo.KeyEscape)
	if open.Peek() || !tt.Focused("语言按钮") {
		t.Fatal("Escape did not dismiss to the trigger")
	}
	click(t, tt, "语言按钮")
	tt.Type("JS")
	tt.Key(0, mygo.KeyDown)
	tt.Key(0, mygo.KeyUp)
	tt.Key(0, mygo.KeyEnter)
	if open.Peek() || value != "JavaScript" {
		t.Fatalf("JS alias selected %q, open=%v", value, open.Peek())
	}
	click(t, tt, "语言按钮")
	tt.Type("C++")
	click(t, tt, "C++")
	if open.Peek() || value != "C++" {
		t.Fatalf("pointer chose %q, open=%v", value, open.Peek())
	}
	click(t, tt, "语言按钮")
	click(t, tt, "另一面板")
	if open.Peek() || !tt.Focused("另一面板") {
		t.Fatal("outside click did not dismiss and focus its own input")
	}
	open.Set(true) // a controlled update while the other pane owns the keyboard
	tt.Frame()
	tt.Type("elsewhere")
	tt.Key(0, mygo.KeyEnter)
	if other.Peek() != "elsewhere" || value != "C++" || !tt.Focused("另一面板") {
		t.Fatalf("inactive picker took input from the other pane, text=%q, language=%q", other.Peek(), value)
	}

	open.Set(false)
	top.Set(376)
	tt.Frame()
	click(t, tt, "语言按钮")
	panel, button = bounds(t, tt, "代码语言"), bounds(t, tt, "语言按钮")
	if panel.Y+panel.H != button.Y-4 {
		t.Fatalf("near the bottom the panel must flip above the trigger, panel=%+v, trigger=%+v", panel, button)
	}
	list := bounds(t, tt, "语言列表")
	tt.Scroll(pt(list.X+40, list.Y+40), 0, 128)
	first, ok := tt.AccessByRole(mygo.RoleListItem, "Plain Text")
	if !ok || !first.Offscreen || !tt.Focused("搜索语言") {
		t.Fatal("wheel did not scroll the list independently of the search field")
	}
	tt.Key(0, mygo.KeyTab)
	if open.Peek() || !tt.Focused("另一面板") {
		t.Fatal("Tab did not leave the language picker for the next pane")
	}
}

func TestCodeLanguagePickerArrowBudget(t *testing.T) {
	open := mygo.NewSignal(false)
	value := "Plain Text"
	tt := guardTester(t, mygo.NewTester(func() {
		block := mygo.Column().Style(s.Width(250), s.Height(32))
		block.Children(func() {
			trigger := mygo.ButtonBase().Style(s.Height(22), s.Width(90)).Label("语言按钮")
			trigger.OnClick(func() { open.Set(!open.Peek()) })
			codeLanguagePicker(block, trigger, open, &value)
		})
	}, 400, 400))

	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyEnter)
	tt.Frame()

	before := tt.Stats()
	tt.Key(0, mygo.KeyDown)
	tt.Frame()
	after := tt.Stats()
	if made := after.Made - before.Made; made != 0 {
		t.Errorf("KeyDown rebuilt %d nodes, want 0", made)
	}
	if bindings := after.Bindings - before.Bindings; bindings > 6 {
		t.Errorf("KeyDown ran %d bindings, want <= 6", bindings)
	}

	beforeUp := tt.Stats()
	tt.Key(0, mygo.KeyUp)
	tt.Frame()
	afterUp := tt.Stats()
	if made := afterUp.Made - beforeUp.Made; made != 0 {
		t.Errorf("KeyUp rebuilt %d nodes, want 0", made)
	}
	if bindings := afterUp.Bindings - beforeUp.Bindings; bindings > 6 {
		t.Errorf("KeyUp ran %d bindings, want <= 6", bindings)
	}
}
