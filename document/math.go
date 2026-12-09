package document

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Native TeX boxes share the paragraph baseline. Unknown commands keep the original source visible.
type mathGlyph struct {
	text       string
	size, x, y float32
}
type mathRule struct{ x, y, w, h float32 }
type mathBox struct {
	width, up, down float32
	glyphs          []mathGlyph
	rules           []mathRule
}

func (b *mathBox) place(child mathBox, x, baseline float32) {
	b.width = max(b.width, x+child.width)
	b.up = max(b.up, child.up-baseline)
	b.down = max(b.down, child.down+baseline)
	for _, g := range child.glyphs {
		g.x += x
		g.y += baseline
		b.glyphs = append(b.glyphs, g)
	}
	for _, r := range child.rules {
		r.x += x
		r.y += baseline
		b.rules = append(b.rules, r)
	}
}
func (b mathBox) paint(p *mygo.Painter, r mygo.Rect, color s.Color) {
	y := r.Y + b.up
	for _, g := range b.glyphs {
		p.RichText(r.X+g.x, y+g.y, 0, mygo.Span{Text: g.text, Style: s.Of(s.Font("serif"), s.FontSize(g.size), s.TextColor(color))})
	}
	for _, line := range b.rules {
		p.Fill(mygo.Rect{X: r.X + line.x, Y: y + line.y, W: line.w, H: line.h}, color, 0)
	}
}

type mathParser struct {
	c     *mygo.Context
	rest  string
	valid bool
}

func layoutMath(tex string, size float32) (mathBox, bool) {
	c := mygo.Current()
	p := mathParser{c: c, rest: tex, valid: true}
	box := p.sequence(size)
	return box, p.valid && p.rest == "" && box.width > 0
}
func (p *mathParser) glyph(text string, size float32) mathBox {
	l := p.c.ShapeRichText([]mygo.Span{{Text: text, Style: s.Of(s.Font("serif"), s.FontSize(size))}}, s.Attr{}, 0)
	w, h := l.Width, l.Height
	up := h * .77
	return mathBox{width: w, up: up, down: h - up, glyphs: []mathGlyph{{text: text, size: size, y: -up}}}
}
func (p *mathParser) next() rune {
	r, n := utf8.DecodeRuneInString(p.rest)
	p.rest = p.rest[n:]
	return r
}
func (p *mathParser) take(prefix string) bool {
	if strings.HasPrefix(p.rest, prefix) {
		p.rest = p.rest[len(prefix):]
		return true
	}
	return false
}
func (p *mathParser) sequence(size float32) mathBox {
	var row mathBox
	for p.valid && p.rest != "" && p.rest[0] != '}' {
		base := p.atom(size)
		width := base.width
		for p.valid && p.rest != "" && (p.rest[0] == '_' || p.rest[0] == '^') {
			script := p.next()
			sub := p.atom(size * .72)
			offset := size * .28
			if script == '^' {
				offset = -size * .54
			}
			base.place(sub, width+1, offset)
		}
		row.place(base, row.width, 0)
	}
	return row
}
func (p *mathParser) atom(size float32) mathBox {
	if p.rest == "" {
		p.valid = false
		return mathBox{}
	}
	r := p.next()
	switch r {
	case '{':
		b := p.sequence(size)
		if !p.take("}") {
			p.valid = false
		}
		return b
	case '}', '^', '_', '&':
		p.valid = false
		return mathBox{}
	case '\\':
		end := 0
		for end < len(p.rest) && ((p.rest[end] >= 'a' && p.rest[end] <= 'z') || (p.rest[end] >= 'A' && p.rest[end] <= 'Z')) {
			end++
		}
		if end == 0 {
			if p.rest == "" {
				p.valid = false
				return mathBox{}
			}
			switch literal := p.next(); literal {
			case ',', ';', ':', ' ':
				return mathBox{width: size * .2}
			case '{', '}', '%', '_', '#', '&', '$':
				return p.glyph(string(literal), size)
			default:
				p.valid = false
				return mathBox{}
			}
		}
		name := p.rest[:end]
		p.rest = p.rest[end:]
		switch name {
		case "frac", "dfrac", "tfrac":
			a, b := p.atom(size*.84), p.atom(size*.84)
			w := max(a.width, b.width) + 4
			axis := -size * .24
			box := mathBox{width: w, rules: []mathRule{{0, axis, w, 1}}}
			box.place(a, (w-a.width)/2, axis-2-a.down)
			box.place(b, (w-b.width)/2, axis+3+b.up)
			return box
		case "sqrt":
			body := p.atom(size)
			root := p.glyph("√", size)
			root.rules = append(root.rules, mathRule{root.width, -body.up, body.width + 1, 1})
			root.place(body, root.width, 0)
			return root
		case "left", "right", "displaystyle":
			return mathBox{}
		case "mathrm", "text", "operatorname":
			return p.atom(size)
		case "quad":
			return mathBox{width: size}
		case "qquad":
			return mathBox{width: size * 2}
		case "lim", "sin", "cos", "tan", "log", "ln", "min", "max":
			return p.glyph(name, size)
		}
		if symbol, ok := mathSymbols[name]; ok {
			return p.glyph(symbol, size)
		}
		p.valid = false
		return mathBox{}
	}
	if unicode.IsSpace(r) {
		return mathBox{width: size * .18}
	}
	if r == '-' {
		r = '−'
	}
	return p.glyph(string(r), size)
}

var mathSymbols = map[string]string{
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ε", "theta": "θ", "lambda": "λ", "mu": "μ", "pi": "π", "rho": "ρ", "sigma": "σ", "phi": "φ", "omega": "ω", "Delta": "Δ", "Gamma": "Γ", "Omega": "Ω", "Sigma": "Σ", "Phi": "Φ",
	"sum": "∑", "prod": "∏", "int": "∫", "infty": "∞", "pm": "±", "mp": "∓", "cdot": "·", "times": "×", "div": "÷", "ge": "≥", "geq": "≥", "le": "≤", "leq": "≤", "ne": "≠", "neq": "≠", "approx": "≈", "to": "→", "rightarrow": "→", "leftarrow": "←", "ldots": "…", "cdots": "⋯", "partial": "∂", "nabla": "∇", "in": "∈", "notin": "∉", "forall": "∀", "exists": "∃", "langle": "⟨", "rangle": "⟩",
}
