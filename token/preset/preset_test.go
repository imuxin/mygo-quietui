package preset_test

import (
	"runtime"
	"testing"
	"time"

	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestQuietPresets(t *testing.T) {
	light, dark := preset.Light(), preset.Dark()
	if light != preset.Light() || dark != preset.Dark() || light.Group != dark.Group {
		t.Fatal("preset identity changed")
	}
	checks := []struct {
		role token.Color
		want string
	}{
		{dark.Colors.Background, "#1c1c1c"}, {dark.Colors.Popover, "#262626"}, {dark.Colors.Accent, "#404040"},
		{dark.Colors.Foreground, "#fafafa"}, {dark.Colors.MutedForeground, "#a1a1a1"},
		{dark.Colors.Primary, "#e5e5e5"}, {dark.Colors.PrimaryForeground, "#171717"},
		{dark.Colors.SecondaryHover, "#313131"}, {light.Colors.SecondaryHover, "#e9e9e9"},
		{dark.Colors.Destructive, "#ff6467"}, {light.Colors.Destructive, "#e7000b"},
		{dark.Colors.Paper, "#2c2c2e"}, {dark.Colors.RaisedHover, "#ffffff0f"},
		{light.Colors.OutlineHover, "#f5f5f5"}, {dark.Colors.OutlineHover, "#ffffff13"},
		{light.Colors.OutlineBorder, "#e5e5e5"}, {dark.Colors.OutlineBorder, "#ffffff26"},
		{dark.Colors.ToggleOutline, "#00000000"}, {dark.Colors.GhostHover, "#26262680"},
		{light.Colors.DestructiveHover, "#e7000b33"}, {dark.Colors.DestructiveHover, "#ff64674d"},
		{light.Colors.SegmentInactiveInk, "#0a0a0a99"}, {dark.Colors.SegmentSelected, "#ffffff0b"},
		{light.Colors.SwitchThumbOn, "#ffffff"}, {dark.Colors.SwitchThumbOff, "#fafafa"}, {dark.Colors.SwitchThumbOn, "#171717"},
		{dark.Colors.ScrollThumb, "#fafafa1a"}, {dark.Colors.ScrollThumbHeld, "#fafafa59"},
		{light.Colors.Syntax.Keyword, "#b2565c"}, {dark.Colors.Syntax.Keyword, "#c4666b"},
		{light.Colors.Syntax.Type, "#3878b1"}, {dark.Colors.Syntax.Type, "#4c8cc6"},
		{light.Colors.Chips[0].Fill, "#bedbff"}, {dark.Colors.Chips[4].Ink, "#ff637e"}, {light.Colors.Chips[9].Ink, "#6b6b6b"},
	}
	for _, tc := range checks {
		if got := tc.role.HexString(); got != tc.want {
			t.Errorf("token %+v = %s, want %s", tc.role, got, tc.want)
		}
	}
	if dark.Colors.Border.A != 0.1 || dark.Colors.Input.A != 0.15 || dark.Colors.Control.A != float32(0.15)*0.3 || dark.Colors.ControlHover.A != 0.075 || dark.Colors.Overlay.A != 0.1 || dark.Colors.Chips[8].Fill.A != 0.6 {
		t.Fatalf("dark alpha recipes changed: %+v", dark.Colors)
	}
	g := light.Geo
	wantDark := g
	wantDark.SegmentBorderWidth = 1
	if g.Radius != 12 || g.RowRadius != 8 || g.ControlRadius != 10 || g.CardRadius != 16 || g.ToastRadius != 20 || g.ToolHeight != 28 || g.MenuRow != 32 || g.ControlHeight != 36 ||
		g.SwitchWidth != 32 || g.SwitchHeight != 18.4 || g.SwitchThumb != 16 || g.SegmentBorderWidth != 0 || dark.Geo != wantDark {
		t.Errorf("geometry changed: %+v", g)
	}
	if dark.Motion.Switch != 150*time.Millisecond || dark.Motion.ScrollHold != 600*time.Millisecond || dark.Motion.ToastFade != 300*time.Millisecond {
		t.Errorf("motion changed: %+v", dark.Motion)
	}
	copy := light.Clone()
	copy.Colors.Chips[0] = token.ColorPair{}
	copy.Shadows.Toast.Layers[0] = token.Shadow{}
	if light.Colors.Chips[0].Fill.A == 0 || light.Shadows.Toast.Layers[0].Color.A == 0 {
		t.Fatal("clone mutated preset")
	}
}

func TestCodeBlockColors(t *testing.T) {
	light, dark := &preset.Light().Colors, &preset.Dark().Colors
	l, d := light.ResolvedCodeBlock(), dark.ResolvedCodeBlock()
	for _, tc := range []struct {
		role                string
		light, dark         token.Color
		wantLight, wantDark string
	}{
		{"body", l.Body, d.Body, "#fbfbfb", "#1f1f1f"},
		{"gutter", l.Gutter, d.Gutter, "#f8f8f8", "#212121"},
		{"gutter line", l.GutterLine, d.GutterLine, "#e8e8e8", "#2c2c2c"},
		{"border", l.Border, d.Border, "#eaebeb", "#292a2a"},
		{"hover border", l.HoverBorder, d.HoverBorder, "#c9cacb", "#414142"},
		{"line number", l.LineNumber, d.LineNumber, "#c2c2c3", "#474748"},
		{"caption", l.Caption, d.Caption, "#7e8287", "#797d82"},
		{"empty caption", l.CaptionPlaceholder, d.CaptionPlaceholder, "#9c9fa0", "#616465"},
		{"plain code", l.Text, d.Text, "#4c4d50", "#aeb0b3"},
		{"expanded language", l.Language, d.Language, "#1f2225", "#dee2e6"},
		{"caret", l.Caret, d.Caret, "#3a85f7", "#3a85f7"},
		{"toolbar labels and folded language", l.ToolText, d.ToolText, "#737477", "#a1a1a1"},
		{"icons", l.Icon, d.Icon, "#191919", "#caced0"},
		{"divider", l.Divider, d.Divider, "#0000000f", "#ffffff0f"},
		{"toolbar hover", l.Hover, d.Hover, "#0000000f", "#ffffff0f"},
		{"fold hover", l.Hover.Alpha(.75), d.Hover.Alpha(.75), "#0000000b", "#ffffff0b"},
		{"toolbar pressed", l.Pressed, d.Pressed, "#1f232933", "#dbe0e933"},
	} {
		if left, right := tc.light.HexString(), tc.dark.HexString(); left != tc.wantLight || right != tc.wantDark {
			t.Errorf("%s light/dark = %s, %s; want %s, %s", tc.role, left, right, tc.wantLight, tc.wantDark)
		}
	}
	if l.Divider.A != .06 || d.Divider.A != .06 || l.Hover.A != .06 || d.Hover.A != .06 {
		t.Error("stock Craft uses the unrounded 6% overlay")
	}
}

func TestFeishuCodeBlockColors(t *testing.T) {
	light := preset.WithFeishuCodeBlocks(preset.Light()).Colors
	dark := preset.WithFeishuCodeBlocks(preset.Dark()).Colors
	l, d := light.ResolvedCodeBlock(), dark.ResolvedCodeBlock()
	for _, tc := range []struct {
		role                string
		light, dark         token.Color
		wantLight, wantDark string
	}{
		{"body", l.Body, d.Body, "#f5f6f7", "#222324"},
		{"border", l.Border, d.Border, "#dee0e3", "#303234"},
		{"hover border", l.HoverBorder, d.HoverBorder, "#336df4", "#3f7bff"},
		{"ordinary code", l.Text, d.Text, "#2b2f36", "#ccd2db"},
		{"expanded language", l.Language, d.Language, "#1f2329", "#dbe0e9"},
		{"action labels", l.ToolText, d.ToolText, "#646a73", "#8d949d"},
		{"numbers", l.LineNumber, d.LineNumber, "#646a73", "#8d949d"},
		{"caption", l.Caption, d.Caption, "#7e8287", "#797d82"},
		{"empty caption", l.CaptionPlaceholder, d.CaptionPlaceholder, "#9c9fa0", "#616465"},
		{"icons", l.Icon, d.Icon, "#191919", "#ccd2db"},
	} {
		if a, b := tc.light.HexString(), tc.dark.HexString(); a != tc.wantLight || b != tc.wantDark {
			t.Errorf("%s light/dark = %s, %s; want %s, %s", tc.role, a, b, tc.wantLight, tc.wantDark)
		}
	}
	for _, colors := range []token.CodeBlockColors{l, d} {
		clear := token.RGBA(0, 0, 0, 0)
		if colors.Gutter != clear || colors.GutterLine != clear || colors.Caret != colors.Language ||
			colors.Divider != colors.Language.WithAlpha(.15) || colors.Hover != colors.Language.WithAlpha(.10) ||
			colors.FoldHover != colors.Language.WithAlpha(.08) || colors.Pressed != colors.Language.WithAlpha(.20) {
			t.Errorf("Feishu code-block overlays = %+v", colors)
		}
	}
}

func TestCodeBlockPresetGeometry(t *testing.T) {
	for _, tc := range []struct {
		name string
		geo  token.Geometry
		want token.CodeBlockGeometry
	}{
		{"Craft", preset.Light().Geo, token.CodeBlockGeometry{
			Radius: 6, HeaderInset: 6, CaptionStart: 46, CaptionHeight: 28, FoldStart: 6, FoldedHeight: 36,
			BodyTop: 36, BodyEnd: 16, BodyBottom: 12, NumberWidth: 36, NumberInset: 9, ColumnGap: 10,
			FontSize: 13, LineHeight: 20, NumberSize: 12, ToolIcon: 14, WrapDivider: -3,
		}},
		{"Feishu", preset.WithFeishuCodeBlocks(nil).Geo, token.CodeBlockGeometry{
			Radius: 8, HeaderInset: 8, CaptionStart: 28, CaptionHeight: 30, FoldStart: 3, FoldedHeight: 38,
			BodyTop: 40, BodyEnd: 20, BodyBottom: 26, NumberWidth: 35, NumberInset: 0, ColumnGap: 24,
			FontSize: 14, LineHeight: 22, NumberSize: 14, ToolIcon: 16, WrapDivider: -9,
		}},
	} {
		if got := tc.geo.ResolvedCodeBlock(); tc.geo.CodeBlock != tc.want || got != tc.want {
			t.Errorf("%s geometry = %+v, resolved to %+v", tc.name, tc.geo.CodeBlock, got)
		}
	}
}

func TestCodeBlockFont(t *testing.T) {
	const path = "fonts.codeBlock"
	craft := token.ThemeToDocument(preset.Light())
	if _, ok := craft.Sets[0].Tokens[path]; ok {
		t.Fatal("the base theme exported a font override")
	}
	legacy, err := token.DocumentToTheme(craft, "")
	if err != nil || legacy.Fonts.ResolvedCodeBlock() != "monospace" {
		t.Fatalf("legacy code-block family = %v, %v", legacy, err)
	}

	family := "Noto Sans Mono"
	switch runtime.GOOS {
	case "darwin", "ios":
		family = "Menlo"
	case "windows":
		family = "Consolas"
	case "js", "wasip1":
		family = "JetBrains Mono"
	}
	feishu := preset.WithFeishuCodeBlocks(nil)
	if got := feishu.Fonts.ResolvedCodeBlock(); got != family+", monospace" {
		t.Fatalf("Feishu code-block family = %q", got)
	}
	tokens := token.ThemeToDocument(feishu).Sets[0].Tokens
	if got := tokens[path]; got != (token.TokenEntry{Type: "string", Value: family}) {
		t.Errorf("Feishu font token = %+v", got)
	}
}

func TestFeishuCodeBlocksPreserveBaseTheme(t *testing.T) {
	base := preset.Dark().Clone()
	base.ID = "custom-dark"
	base.Geo.TableRow = 52
	base.Colors.PaperInk, base.Colors.Code = token.OKLCH(.7, .2, 21), token.RGB(10, 20, 30)
	before := *base
	styled := preset.WithFeishuCodeBlocks(base)
	if *base != before || styled.Geo.CodeBlock == before.Geo.CodeBlock || styled.Colors.CodeBlock == before.Colors.CodeBlock {
		t.Fatal("Feishu must supply an independent code-block layout and palette")
	}
	styled.Geo.CodeBlock, styled.Colors.CodeBlock = before.Geo.CodeBlock, before.Colors.CodeBlock
	styled.Fonts.CodeBlock = before.Fonts.CodeBlock
	if *styled != before {
		t.Fatal("applying the Feishu code style changed another theme token")
	}
}

func TestAuthoredSceneColors(t *testing.T) {
	for _, tc := range []struct {
		filter      token.SceneFilter
		input, want string
	}{
		{preset.Light().BoardFilter, "#2957b1", "#2957b1"},
		{preset.Dark().BoardFilter, "#ffffff", "#121212"},
		{preset.Dark().BoardFilter, "#000000", "#ededed"},
		{preset.Dark().BoardFilter, "#1e1e1e", "#d3d3d3"},
		{preset.Dark().BoardFilter, "#e03131", "#ff8383"},
		{preset.Dark().BoardFilter, "#003f8c", "#8ec4ff"},
		{token.SceneFilter{Invert: .31, HueRotateDegrees: 72}, "#2957b1", "#8b6489"},
	} {
		r, g, b, _ := token.MustHex(tc.input).ToSRGB()
		got := token.RGB(tc.filter.RGB(r, g, b)).HexString()
		if got != tc.want {
			t.Errorf("%+v applied to %s = %s, want %s", tc.filter, tc.input, got, tc.want)
		}
	}
}

func TestElevationRecipes(t *testing.T) {
	light, dark := preset.Light().Shadows, preset.Dark().Shadows
	if dark.XS != (token.Elevation{}) || dark.Small != (token.Elevation{}) || dark.Rest.Layers[0].Color.A != 0.15 || dark.Sheet.Layers[0].Color.A != 0.105 {
		t.Fatal("dark translucent and opaque resting surfaces need different shadows")
	}
	for _, tc := range []struct {
		e       token.Elevation
		ring    string
		shadows [2][4]float32
	}{
		{light.Frame, "#0000001a", [2][4]float32{{1, 1, -1, .10}, {1, 2, 0, .05}}},
		{dark.Frame, "#ffffff1f", [2][4]float32{{1, 2, 0, .4}}},
		{light.Popover, "#00000014", [2][4]float32{{8, 24, -6, .14}, {2, 6, -2, .06}}},
		{dark.Popover, "#ffffff24", [2][4]float32{{12, 32, -8, .60}}},
		{light.Toast, "#00000014", [2][4]float32{{4, 12, -2, .10}, {1, 3, 0, .06}}},
		{dark.Toast, "#ffffff24", [2][4]float32{{4, 12, -2, .42}, {1, 3, 0, .25}}},
		{light.Dialog, "#00000014", [2][4]float32{{24, 48, -12, .18}, {4, 12, -4, .06}}},
		{dark.Dialog, "#ffffff24", [2][4]float32{{24, 48, -12, .60}}},
	} {
		if tc.e.RingWidth != .5 || tc.e.Ring.HexString() != tc.ring {
			t.Errorf("wrong elevation edge: %+v", tc.e)
		}
		for i, l := range tc.e.Layers {
			if got := [4]float32{l.Y, l.Blur, l.Spread, l.Color.A}; got != tc.shadows[i] {
				t.Errorf("layer %d = %v, want %v", i, got, tc.shadows[i])
			}
		}
	}
	if dark.Plane.Layers[1].X != -1 || light.Sheet.RingWidth != 0 {
		t.Error("plane direction or sheet edge changed")
	}
}
