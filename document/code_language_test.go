package document

import (
	"slices"
	"strings"
	"testing"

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
	open, value, other := false, custom, ""
	top := float32(12)
	tt := mygo.NewTester(func(c *mygo.Context) {
		mygo.Row(c).Fill().Padding(top, 12, 12).Gap(40).AlignItems(mygo.Start).Children(func() {
			block := mygo.Column(c).Size(250, 32).Clip()
			block.Children(func() {
				trigger := mygo.ButtonBase(c).Height(22).Width(90).Label("语言按钮")
				trigger.Children(func() { mygo.Text(c, codeLanguageName(value)) })
				if trigger.Clicked() {
					open = !open
				}
				codeLanguagePicker(c, block, trigger, &open, &value)
			})
			mygo.TextInputBase(c, &other).Size(150, 28).Label("另一面板")
		})
	}, 620, 420)

	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyEnter)
	panel := bounds(t, tt, "代码语言")
	button := bounds(t, tt, "语言按钮")
	if !open || !tt.Focused("搜索语言") || panel.X != button.X || panel.Y != button.Y+button.H+4 || panel.W != 240 || bounds(t, tt, "语言列表").H != 288 {
		t.Fatalf("open=%v, search focus=%v, button=%+v, panel=%+v", open, tt.Focused("搜索语言"), button, panel)
	}
	tt.Move(590, 395)
	tt.Key(0, mygo.KeyUp) // wrap from Plain Text to the raw custom name
	choice, ok := tt.AccessByRole(mygo.RoleOption, custom)
	if !ok || !choice.Selected || !choice.Focused || choice.Bounds.H != 32 {
		t.Fatalf("custom option after wrapping and scrolling = %+v", choice)
	}
	tt.Key(0, mygo.KeyEnter)
	if open || value != custom || !tt.Focused("语言按钮") {
		t.Fatalf("choosing the custom value left open=%v, value=%q", open, value)
	}

	click(t, tt, "语言按钮")
	tt.Type("zz-no-language")
	tt.Key(0, mygo.KeyEnter)
	if !open || value != custom || !tt.HasText("无匹配结果") {
		t.Fatalf("empty search submitted open=%v, value=%q", open, value)
	}
	tt.Key(0, mygo.KeyEscape)
	if open || !tt.Focused("语言按钮") {
		t.Fatal("Escape did not dismiss to the trigger")
	}
	click(t, tt, "语言按钮")
	tt.Type("JS")
	tt.Key(0, mygo.KeyDown)
	tt.Key(0, mygo.KeyUp)
	tt.Key(0, mygo.KeyEnter)
	if open || value != "JavaScript" {
		t.Fatalf("JS alias selected %q, open=%v", value, open)
	}
	click(t, tt, "语言按钮")
	tt.Type("C++")
	click(t, tt, "C++")
	if open || value != "C++" {
		t.Fatalf("pointer chose %q, open=%v", value, open)
	}
	click(t, tt, "语言按钮")
	click(t, tt, "另一面板")
	if open || !tt.Focused("另一面板") {
		t.Fatal("outside click did not dismiss and focus its own input")
	}
	open = true // a controlled update while the other pane owns the keyboard
	tt.Frame()
	tt.Type("elsewhere")
	tt.Key(0, mygo.KeyEnter)
	if other != "elsewhere" || value != "C++" || !tt.Focused("另一面板") {
		t.Fatalf("inactive picker took input from the other pane, text=%q, language=%q", other, value)
	}

	open, top = false, 376
	tt.Frame()
	click(t, tt, "语言按钮")
	panel, button = bounds(t, tt, "代码语言"), bounds(t, tt, "语言按钮")
	if panel.Y+panel.H != button.Y-4 {
		t.Fatalf("near the bottom the panel must flip above the trigger, panel=%+v, trigger=%+v", panel, button)
	}
	list := bounds(t, tt, "语言列表")
	tt.Scroll(list.X+40, list.Y+40, 0, 128)
	first, ok := tt.AccessByRole(mygo.RoleOption, "Plain Text")
	if !ok || !first.Offscreen || !tt.Focused("搜索语言") {
		t.Fatal("wheel did not scroll the list independently of the search field")
	}
	tt.Key(0, mygo.KeyTab)
	if open || !tt.Focused("另一面板") {
		t.Fatal("Tab did not leave the language picker for the next pane")
	}
}
