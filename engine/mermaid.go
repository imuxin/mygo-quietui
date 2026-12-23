package engine

import (
	"fmt"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/pele-go"
	"github.com/imuxin/pele-go/raster"
	"github.com/imuxin/pele-go/token/preset"
)

// Mermaid parses and lays out with Pele and rasterizes at display scale.
// Keep diagram resources local. The returned picture can open the same viewer
// as an ordinary image.
func Mermaid(source string, dark bool) (*document.Picture, error) {
	palette := preset.Light()
	if dark {
		palette = preset.Dark()
	}
	diagram, err := pele.Parse(source)
	if err != nil {
		return nil, err
	}
	fonts := raster.DefaultFonts()
	drawing, err := diagram.Layout(pele.Options{Theme: palette, Measurer: fonts.Measure, MaxWidth: 820})
	if err != nil {
		return nil, err
	}
	if drawing.Width <= 0 || drawing.Height <= 0 {
		return nil, fmt.Errorf("empty Mermaid diagram")
	}
	img, err := raster.Render(drawing, raster.Options{Theme: palette, Scale: 2, Fonts: fonts})
	if err != nil {
		return nil, err
	}
	return &document.Picture{Bitmap: mygo.NewBitmap(img), Width: float32(drawing.Width), Alt: "Mermaid", Source: "mermaid"}, nil
}

// NewCode builds an editable code block with Pele previews for Mermaid.
func NewCode(lang, source string) *document.Code {
	code := &document.Code{Source: source, Language: lang, Wrap: true}
	if strings.EqualFold(lang, "mermaid") {
		// Prepare the common case during decode and keep both appearances per block.
		type result struct {
			source  string
			picture *document.Picture
			err     error
		}
		var cache [2]result
		render := func(src string, mode int) result {
			if v := cache[mode]; v.source == src && (v.picture != nil || v.err != nil) {
				return v
			}
			pic, err := Mermaid(src, mode == 1)
			cache[mode] = result{src, pic, err}
			return cache[mode]
		}
		render(source, 0)
		code.Preview = func(source string, t *token.Theme) (*document.Picture, error) {
			mode := 0
			if t.Mode == token.Dark {
				mode = 1
			}
			v := render(source, mode)
			return v.picture, v.err
		}
	}
	return code
}
