package token_test

import (
	"bytes"
	"fmt"
	"go/format"
	"go/parser"
	gotoken "go/token"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestPresetExchange(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme *token.Theme
	}{
		{"craft-light", preset.Light()}, {"craft-dark", preset.Dark()},
		{"feishu-light", preset.WithFeishuCodeBlocks(preset.Light())}, {"feishu-dark", preset.WithFeishuCodeBlocks(preset.Dark())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.theme
			var encoded bytes.Buffer
			var exporter token.Exporter = token.JSONExporter{}
			if err := exporter.Export(token.ThemeToDocument(want), &encoded); err != nil {
				t.Fatal(err)
			}
			var importer token.Importer = token.JSONImporter{}
			doc, err := importer.Import(bytes.NewReader(encoded.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			got, err := token.DocumentToTheme(doc, want.ID)
			if err != nil || got == nil || *got != *want {
				t.Fatalf("theme round trip differs: %v\ngot  %+v\nwant %+v", err, got, want)
			}
			var css bytes.Buffer
			if err := (token.CSSExporter{}).Export(doc, &css); err != nil {
				t.Fatal(err)
			}
			for _, value := range []string{":root {", "--colors-background:", "--geo-control-height:", "--motion-hover:", "--shadows-dialog-layers-0:",
				"--colors-outline-border:", "--colors-destructive-hover:", "--colors-code-block-hover-border:", "--colors-syntax-attribute:", "--colors-segment-selected:",
				"--colors-switch-thumb-on:", "--colors-scroll-thumb-held:", "--geo-segment-border-width:", "--opacity-switch-track-off:",
				"--geo-code-block-number-inset:", fmt.Sprintf("--geo-code-block-wrap-divider: %gpx;", want.Geo.CodeBlock.WrapDivider),
				"--board-filter-invert:", "--board-filter-hue-rotate-degrees:", "--motion-tooltip-delay: 0ms;"} {
				if !strings.Contains(css.String(), value) {
					t.Errorf("CSS omitted %q", value)
				}
			}
		})
	}
}

func TestPartialCodeBlockExchange(t *testing.T) {
	legacy := preset.Dark().Clone()
	legacy.Colors.PaperInk = token.OKLCH(.8, .15, 35)
	legacy.Colors.CodeBlock = token.CodeBlockColors{}
	legacy.Geo.CodeBlock = token.CodeBlockGeometry{}
	doc := token.ThemeToDocument(legacy)
	for path := range doc.Sets[0].Tokens {
		if strings.HasPrefix(path, "geo.codeBlock.") {
			t.Fatalf("legacy theme exported an unauthored dimension %q", path)
		}
	}
	got, err := token.DocumentToTheme(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Geo.ResolvedCodeBlock() != preset.Dark().Geo.CodeBlock || got.Geo.CodeBlock != legacy.Geo.CodeBlock {
		t.Fatalf("legacy geometry = %+v, resolved to %+v", got.Geo.CodeBlock, got.Geo.ResolvedCodeBlock())
	}
	c := &legacy.Colors
	want := token.CodeBlockColors{
		Body: c.Code, Gutter: c.Code, GutterLine: c.Border, Border: c.Border, HoverBorder: c.Border,
		LineNumber: c.MutedForeground, Caption: c.PaperInk, CaptionPlaceholder: c.MutedForeground, Text: c.PaperInk, Language: c.PaperInk,
		ToolText: c.MutedForeground, Icon: c.Foreground, Divider: c.Border, Hover: c.GhostHover, FoldHover: c.GhostHover.Alpha(.75),
		Pressed: c.ControlPressed, Caret: c.Selection.WithAlpha(1), Selection: c.Selection,
	}
	if *got != *legacy || got.Colors.ResolvedCodeBlock() != want {
		t.Fatalf("legacy palette resolved to %+v, want %+v", got.Colors.ResolvedCodeBlock(), want)
	}

	// An explicit transparent token can suppress a fill in a partial override.
	doc.Sets[0].Tokens["colors.codeBlock.gutter"] = token.TokenEntry{Value: "{colors.toggleOutline}"}
	doc.Sets[0].Tokens["colors.codeBlock.caption"] = token.TokenEntry{Value: "{colors.link}"}
	doc.Sets[0].Tokens["geo.codeBlock.radius"] = token.TokenEntry{Value: "{geo.cardRadius}"}
	doc.Sets[0].Tokens["geo.codeBlock.numberInset"] = token.TokenEntry{Type: "dimension", Value: map[string]any{"value": 0, "unit": "px"}}
	partial, err := token.DocumentToTheme(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	wantGeo := legacy.Geo.ResolvedCodeBlock()
	wantGeo.Radius, wantGeo.NumberInset = legacy.Geo.CardRadius, 0
	if got := partial.Geo.ResolvedCodeBlock(); got != wantGeo {
		t.Errorf("partial layout resolved to %+v, want %+v", got, wantGeo)
	}
	want.Gutter, want.Caption = c.ToggleOutline, c.Link
	if got := partial.Colors.ResolvedCodeBlock(); got != want || got.Gutter.A != 0 {
		t.Errorf("partial palette resolved to %+v, want %+v", got, want)
	}
	if authored := (token.CodeBlockColors{Gutter: c.ToggleOutline, Caption: c.Link}); partial.Colors.CodeBlock != authored {
		t.Errorf("partial theme gained unauthored colors: %+v", partial.Colors.CodeBlock)
	}
}

func TestMenuGeometryExchange(t *testing.T) {
	stock := preset.Light()
	stockDoc := token.ThemeToDocument(stock)
	for path := range stockDoc.Sets[0].Tokens {
		if strings.HasPrefix(path, "geo.menu.") {
			t.Fatalf("stock preset exported unauthored menu dimension %q", path)
		}
	}
	if got := stock.Geo.ResolvedMenu(); got.Width != 224 || got.RowHeight != 32 || got.FontSize != 14 || got.IconSize != 16 {
		t.Fatalf("stock ResolvedMenu() = %+v", got)
	}

	compact := stock.Clone()
	compact.Geo.Menu = token.MenuGeometry{
		Width: 184, RowHeight: 25, LabelHeight: 22, Padding: 4, Radius: 10, RowRadius: 6,
		FontSize: 12, LineHeight: 16, ShortcutSize: 11, IconSize: 13.5, Gap: 8, PaddingX: 8, SeparatorMargin: 3,
	}
	var encoded bytes.Buffer
	if err := (token.JSONExporter{}).Export(token.ThemeToDocument(compact), &encoded); err != nil {
		t.Fatal(err)
	}
	doc, err := (token.JSONImporter{}).Import(bytes.NewReader(encoded.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := token.DocumentToTheme(doc, compact.ID)
	if err != nil || *got != *compact || got.Geo.ResolvedMenu() != compact.Geo.Menu {
		t.Fatalf("compact menu round trip differs: err=%v got=%+v", err, got)
	}
}

func TestCascadeAndNestedDTCG(t *testing.T) {
	const wire = `{
"sets":[
  {"name":"primitives","tokens":{
    "palette":{"$type":"color","ink":{"$value":{"colorSpace":"oklch","components":[0.75,0.3,210],"alpha":0.5}}},
    "size":{"$type":"dimension","step":{"$value":{"value":1.25,"unit":"px"}}},
    "surface":{"$value":"{palette.ink}"},
    "colors":{"background":{"$value":"{surface}"}},
    "shadows":{"rest":{"layers":{"0":{"$type":"shadow","$value":{
      "color":"{surface}","offsetX":"{size.step}","offsetY":"{size.step}","blur":"{size.step}","spread":"{size.step}"
    }}}}},
    "stops":{"$type":"shadow","$value":["{shadows.rest.layers.0}"]}
  }},
  {"name":"override","tokens":{"palette":{"ink":{"$value":{"colorSpace":"srgb","components":[1,0,0]}}}}}
],
"themes":[{"id":"red","sets":["primitives","override"]},{"id":"blue","sets":["override","primitives"]}]
}`
	doc, err := (token.JSONImporter{}).Import(strings.NewReader(wire))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id    string
		color token.Color
	}{{"red", token.RGB(255, 0, 0)}, {"blue", token.OKLCHA(.75, .3, 210, .5)}} {
		got, err := token.DocumentToTheme(doc, tc.id)
		if err != nil {
			t.Fatal(err)
		}
		wantShadow := token.Shadow{Color: tc.color, X: 1.25, Y: 1.25, Blur: 1.25, Spread: 1.25}
		if got.Colors.Background != tc.color || got.Shadows.Rest.Layers[0] != wantShadow {
			t.Errorf("%s resolved to background %+v and shadow %+v", tc.id, got.Colors.Background, got.Shadows.Rest.Layers[0])
		}
	}
	var css, exported bytes.Buffer
	if err := (token.CSSExporter{}).Export(doc, &css); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`[data-theme="red"]`, `[data-theme="blue"]`, "--colors-background: color(srgb 1 0 0 / 1)", "--stops: 1.25px 1.25px 1.25px 1.25px oklch(0.75 0.3 210 / 0.5)"} {
		if !strings.Contains(css.String(), want) {
			t.Errorf("CSS missing %q", want)
		}
	}
	if err := (token.JSONExporter{}).Export(doc, &exported); err != nil {
		t.Fatal(err)
	}
	again, err := (token.JSONImporter{}).Import(&exported)
	if err != nil {
		t.Fatal(err)
	}
	if again.Sets[0].Name != "primitives" || again.Themes[0].ID != "red" || again.Themes[1].Sets[0] != "override" || again.Sets[0].Tokens["colors.background"].Value != "{surface}" {
		t.Fatalf("exchange lost set order, binding order or alias: %+v", again)
	}
}

func TestImportDiagnosesBrokenBindings(t *testing.T) {
	for _, tc := range []struct{ name, entries, sets, message string }{
		{"cycle in composite", `"a":{"$value":{"v":["{b}"]}},"b":{"$value":"{a}"}`, `["base"]`, "a -> b -> a"},
		{"missing reference", `"a":{"$value":"{gone}"}`, `["base"]`, `missing reference "gone"`},
		{"missing set", `"a":{"$type":"number","$value":4}`, `["base","absent"]`, `missing set "absent"`},
		{"incompatible alias", `"a":{"$type":"color","$value":"{b}"},"b":{"$type":"number","$value":3}`, `["base"]`, `of type "number"`},
		{"pixels for a filter", `"boardFilter.invert":{"$type":"dimension","$value":{"value":0.4,"unit":"px"}}`, `["base"]`, `expected type "number"`},
		{"trailing document", `"a":{"$type":"number","$value":4}`, `["base"]`, "unexpected data"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := fmt.Sprintf(`{"sets":[{"name":"base","tokens":{%s}}],"themes":[{"id":"view","sets":%s}]}`, tc.entries, tc.sets)
			if tc.name == "trailing document" {
				input += " {}"
			}
			_, err := (token.JSONImporter{}).Import(strings.NewReader(input))
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("got %v, want error containing %q", err, tc.message)
			}
		})
	}
}

func TestExchangeNumericPrecision(t *testing.T) {
	want := &token.Theme{ID: "precision", Motion: token.Motion{Hover: time.Nanosecond, Switch: math.MaxInt64, ToastFade: math.MinInt64, TooltipDelay: 75 * time.Millisecond},
		Opacity: token.Opacity{SwitchTrackOff: .4123456789012345}, BoardFilter: token.SceneFilter{Invert: .3141592653589793, HueRotateDegrees: -72.5}}
	var encoded bytes.Buffer
	if err := (token.JSONExporter{}).Export(token.ThemeToDocument(want), &encoded); err != nil {
		t.Fatal(err)
	}
	doc, err := (token.JSONImporter{}).Import(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	got, err := token.DocumentToTheme(doc, "")
	if err != nil || *got != *want {
		t.Fatalf("numeric tokens lost precision: %+v, %v", got, err)
	}
	var css bytes.Buffer
	if err := (token.CSSExporter{}).Export(doc, &css); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"--opacity-switch-track-off: 0.4123456789012345;", "--board-filter-invert: 0.3141592653589793;", "--board-filter-hue-rotate-degrees: -72.5;"} {
		if !strings.Contains(css.String(), line) {
			t.Errorf("CSS omitted %q", line)
		}
	}
}

func TestGeneratedPresetsCompileAndRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	const module = "github.com/imuxin/mygo-quietui"
	write("go.mod", fmt.Sprintf("module generated.test/theme\n\ngo 1.27.3\n\nrequire %s v0.0.0\nreplace %s => %q\n", module, module, root))
	wide := preset.WithFeishuCodeBlocks(preset.Light())
	wide.ID = "feishu-wide"
	wide.Colors.Primary = token.OKLCHA(.65, .21, 145, .9)
	wide.Geo.Menu = token.MenuGeometry{Width: 196, RowHeight: 28, Padding: 4, Radius: 10, RowRadius: 6, FontSize: 13, LineHeight: 18, ShortcutSize: 11, IconSize: 14, Gap: 6, PaddingX: 8, SeparatorMargin: 3}
	cases := append(preset.All(), wide)
	var factories []string
	for i, theme := range cases {
		name := fmt.Sprintf("Preset%d", i)
		var source bytes.Buffer
		exporter := token.GoCodeExporter{PackageName: "generated", FuncName: name}
		if err := exporter.Export(token.ThemeToDocument(theme), &source); err != nil {
			t.Fatal(err)
		}
		if _, err := parser.ParseFile(gotoken.NewFileSet(), name+".go", source.Bytes(), parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		formatted, err := format.Source(source.Bytes())
		if err != nil || !bytes.Equal(formatted, source.Bytes()) {
			t.Fatalf("generated %s is not formatted: %v", name, err)
		}
		write(name+".go", source.String())
		factories = append(factories, name)
	}
	write("presets_test.go", fmt.Sprintf(`package generated
import ("testing"; "%s/token"; "%s/token/preset")
func TestFactories(t *testing.T) {
	wide := preset.WithFeishuCodeBlocks(preset.Light())
	wide.ID = "feishu-wide"
	wide.Colors.Primary = token.OKLCHA(.65, .21, 145, .9)
	wide.Geo.Menu = token.MenuGeometry{Width: 196, RowHeight: 28, Padding: 4, Radius: 10, RowRadius: 6, FontSize: 13, LineHeight: 18, ShortcutSize: 11, IconSize: 14, Gap: 6, PaddingX: 8, SeparatorMargin: 3}
	wants := append(preset.All(), wide)
	for i, build := range []func() *token.Theme{%s} {
		got, want := build(), wants[i]
		if *got != *want || got == build() { t.Fatalf("invalid generated factory for %%s", want.ID) }
	}
}`, module, module, strings.Join(factories, ",")))
	cmd := exec.Command("go", "test", "-count=1", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated package: %v\n%s", err, out)
	}

	// Verify defaults and identifier validation in GoCodeExporter.
	var def bytes.Buffer
	if err := (token.GoCodeExporter{}).Export(token.ThemeToDocument(preset.Light()), &def); err != nil {
		t.Fatalf("default GoCodeExporter failed: %v", err)
	}
	if !strings.Contains(def.String(), "package main") || !strings.Contains(def.String(), "func BuildTheme()") {
		t.Fatalf("unexpected default GoCodeExporter output:\n%s", def.String())
	}
	for _, bad := range []token.GoCodeExporter{
		{PackageName: "_"},
		{PackageName: "1bad"},
		{FuncName: "_"},
		{FuncName: "init"},
		{FuncName: "token"},
		{PackageName: "main", FuncName: "main"},
	} {
		if err := bad.Export(token.ThemeToDocument(preset.Light()), &bytes.Buffer{}); err == nil {
			t.Errorf("expected validation error for %+v", bad)
		}
	}
}
