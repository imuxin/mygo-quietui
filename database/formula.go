package database

import (
	"errors"
	"github.com/imuxin/mygo-quietui/ui/locale"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Parse an expression once per field. Only numbers, explicit references,
// arithmetic and the four local aggregate functions are admitted. The Go
// parser supplies syntax only; there is no interpreter or function lookup.
type formulaProgram struct {
	fields []string
	eval   func(Record) float64
}

var columnReference = regexp.MustCompile(`\[([^\[\]]+)\]`)

func (t *Table) compileFormula(source, ownID string) (formulaProgram, error) {
	var p formulaProgram
	source = strings.TrimSpace(strings.TrimPrefix(source, "="))
	if len(source) > 4096 {
		return p, errors.New(locale.FormulaTooLong())
	}
	var missing string
	src := columnReference.ReplaceAllStringFunc(source, func(raw string) string {
		name := raw[1 : len(raw)-1]
		for _, field := range t.Fields {
			if field.label() != name && field.key() != name {
				continue
			}
			if !field.numeric() || field.key() == ownID {
				break
			}
			p.fields = append(p.fields, field.key())
			return "_col" + strconv.Itoa(len(p.fields)-1)
		}
		missing = name
		return "?"
	})
	if missing != "" {
		return p, errors.New(locale.RequireNumberField(missing))
	}
	expr, err := parser.ParseExpr(src)
	if err != nil {
		return p, errors.New(locale.CheckTheFormulaSyntax())
	}
	type term func(Record) float64
	var compile func(ast.Expr) term
	compile = func(expr ast.Expr) term {
		switch x := expr.(type) {
		case *ast.BasicLit:
			if n, err := strconv.ParseFloat(x.Value, 64); err == nil {
				return func(Record) float64 { return n }
			}
		case *ast.Ident:
			if text, found := strings.CutPrefix(x.Name, "_col"); found {
				if i, err := strconv.Atoi(text); err == nil && i >= 0 && i < len(p.fields) {
					key := p.fields[i]
					return func(r Record) float64 { return r.Number(key) }
				}
			}
		case *ast.ParenExpr:
			return compile(x.X)
		case *ast.UnaryExpr:
			operand := compile(x.X)
			if operand != nil && x.Op == token.SUB {
				return func(r Record) float64 { return -operand(r) }
			}
			if x.Op == token.ADD {
				return operand
			}
		case *ast.BinaryExpr:
			left, right := compile(x.X), compile(x.Y)
			if left == nil || right == nil {
				return nil
			}
			switch x.Op {
			case token.ADD:
				return func(r Record) float64 { return left(r) + right(r) }
			case token.SUB:
				return func(r Record) float64 { return left(r) - right(r) }
			case token.MUL:
				return func(r Record) float64 { return left(r) * right(r) }
			case token.QUO:
				return func(r Record) float64 { return left(r) / right(r) }
			}
		case *ast.CallExpr:
			name, ok := x.Fun.(*ast.Ident)
			if !ok || len(x.Args) == 0 {
				return nil
			}
			fn := strings.ToUpper(name.Name)
			if fn != "SUM" && fn != "AVG" && fn != "MIN" && fn != "MAX" {
				return nil
			}
			terms := make([]term, len(x.Args))
			for i, arg := range x.Args {
				terms[i] = compile(arg)
				if terms[i] == nil {
					return nil
				}
			}
			return func(r Record) float64 {
				v := terms[0](r)
				for _, arg := range terms[1:] {
					n := arg(r)
					switch fn {
					case "MIN":
						v = math.Min(v, n)
					case "MAX":
						v = math.Max(v, n)
					default:
						v += n
					}
				}
				if fn == "AVG" {
					return v / float64(len(terms))
				}
				return v
			}
		}
		return nil
	}
	p.eval = compile(expr)
	if p.eval == nil {
		return p, errors.New(locale.UnsupportedFormula())
	}
	return p, nil
}
