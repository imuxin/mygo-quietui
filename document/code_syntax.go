package document

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

type codeSpan struct {
	text   string
	color  mygostyle.Color
	weight mygostyle.Weight
	italic bool
}

func (cs codeSpan) span() mygo.Span {
	attrs := []mygostyle.Attr{mygostyle.TextColor(cs.color), mygostyle.Italic(cs.italic)}
	if cs.weight != 0 {
		attrs = append(attrs, mygostyle.FontWeight(cs.weight))
	}
	return mygo.Span{Text: cs.text, Style: mygostyle.Of(attrs...)}
}

func codePalette(colors *token.Colors, ink mygostyle.Color) editor.Theme {
	s := &colors.Syntax
	palette := editor.Theme{Text: ink}
	for kind, role := range [...]token.Color{
		editor.TokenComment: s.Comment, editor.TokenKeyword: s.Keyword, editor.TokenOperator: s.Keyword,
		editor.TokenTag: s.Tag, editor.TokenAttribute: s.Attribute, editor.TokenProperty: s.Attribute,
		editor.TokenString: s.String, editor.TokenEscape: s.String, editor.TokenRegexp: s.String,
		editor.TokenNumber: s.Number, editor.TokenConstant: s.Literal, editor.TokenType: s.Type,
		editor.TokenFunction: s.Function, editor.TokenMeta: s.Function,
		editor.TokenHeading: s.Type, editor.TokenCode: s.String, editor.TokenLink: colors.Link,
		editor.TokenInserted: colors.Success, editor.TokenDeleted: colors.Destructive, editor.TokenInvalid: colors.Destructive,
	} {
		palette.Tokens[kind].Color = theme.Color(role)
	}
	palette.Tokens[editor.TokenComment].Italic = true
	palette.Tokens[editor.TokenEmphasis].Italic = true
	palette.Tokens[editor.TokenHeading].Bold = true
	palette.Tokens[editor.TokenStrong].Bold = true
	return palette
}

func highlightCodeSpans(t *token.Theme, language string, lines []string, ink mygostyle.Color) [][]codeSpan {
	lang := editor.LanguageNamed(language)
	palette := codePalette(&t.Colors, ink)
	var state uint64
	var python pythonSyntax
	var tokens []editor.Token
	result := make([][]codeSpan, len(lines))
	for i, line := range lines {
		switch {
		case strings.EqualFold(language, "mermaid"):
			tokens = mermaidTokens(line, tokens[:0])
		case lang != nil && lang.Name == "Python":
			tokens = python.tokens(line, tokens[:0])
		case lang != nil && lang.Tokenizer != nil:
			tokens, state = lang.Tokenizer.Tokenize(line, state, tokens[:0])
		default:
			tokens = tokens[:0]
		}
		at := 0
		for _, tok := range tokens {
			st := palette.Tokens[tok.Kind]
			span := codeSpan{
				text:   line[at:tok.End],
				color:  palette.TokenColor(tok.Kind),
				italic: st.Italic,
			}
			if st.Bold {
				span.weight = 700
			}
			result[i] = append(result[i], span)
			at = tok.End
		}
		if at < len(line) || len(result[i]) == 0 {
			result[i] = append(result[i], codeSpan{text: line[at:], color: ink})
		}
	}
	return result
}

func highlightCode(t *token.Theme, language string, lines []string, ink mygostyle.Color) [][]mygo.Span {
	raw := highlightCodeSpans(t, language, lines, ink)
	out := make([][]mygo.Span, len(raw))
	for i, row := range raw {
		spans := make([]mygo.Span, len(row))
		for j, cs := range row {
			spans[j] = cs.span()
		}
		out[i] = spans
	}
	return out
}

// Quiet's Python rules color definition names and a fixed set of builtins.
// Quoted text, including f-string interpolations, uses a single string ink.
type pythonSyntax struct {
	quote      string // delimiter of a string continued from the previous line
	definition bool   // the previous word was def or class
}

var pythonLexeme = regexp.MustCompile(`^(?:` +
	`#|(?i:br|rb|fr|rf|[brfu])?(?:"""|'''|"|')|` + // comment or opening quote
	`[0-9](?:[A-Za-z0-9_]|\.[0-9])*|` + // number
	`[_\pL][_\pL\pN]*|[^#'"_\pL0-9]+)`) // identifier or ordinary text

func (s *pythonSyntax) tokens(line string, dst []editor.Token) []editor.Token {
	at := 0
	if s.quote != "" {
		at = s.stringEnd(line, 0)
		dst = append(dst, editor.Token{Kind: editor.TokenString, End: at})
	}
	for at < len(line) {
		lexeme := pythonLexeme.FindString(line[at:])
		at += len(lexeme)
		first, _ := utf8.DecodeRuneInString(lexeme)
		kind := editor.TokenText
		switch {
		case first == '#':
			return append(dst, editor.Token{Kind: editor.TokenComment, End: len(line)})
		case strings.HasSuffix(lexeme, `"`) || strings.HasSuffix(lexeme, `'`):
			s.quote = lexeme[strings.IndexAny(lexeme, `"'`):]
			at = s.stringEnd(line, at)
			kind, s.definition = editor.TokenString, false
		case first >= '0' && first <= '9':
			kind, s.definition = editor.TokenNumber, false
		case first == '_' || unicode.IsLetter(first):
			kind = pythonWord(lexeme, s.definition)
			s.definition = lexeme == "def" || lexeme == "class"
		case strings.TrimSpace(lexeme) != "":
			s.definition = false
		}
		if n := len(dst); n > 0 && dst[n-1].Kind == kind {
			dst[n-1].End = at
		} else {
			dst = append(dst, editor.Token{Kind: kind, End: at})
		}
	}
	return dst
}

func (s *pythonSyntax) stringEnd(line string, at int) int {
	quote := s.quote
	if len(quote) == 3 {
		if end := strings.Index(line[at:], quote); end >= 0 {
			s.quote = ""
			return at + end + len(quote)
		}
		return len(line)
	}
	s.quote = ""
	for i := at; i < len(line); i++ {
		switch line[i] {
		case quote[0]:
			return i + 1
		case '\\':
			i++
			if i == len(line) { // escaped newline continues an ordinary quoted string
				s.quote = quote
			}
		}
	}
	return len(line)
}

func pythonWord(word string, definition bool) editor.TokenKind {
	if definition {
		return editor.TokenFunction
	}
	switch word {
	case "and", "as", "assert", "async", "await", "break", "class", "continue", "def", "del", "elif", "else", "except",
		"finally", "for", "from", "global", "if", "import", "in", "is", "lambda", "nonlocal", "not", "or", "pass",
		"raise", "return", "try", "while", "with", "yield", "match", "case":
		return editor.TokenKeyword
	case "True", "False", "None":
		return editor.TokenConstant
	case "print", "len", "range", "int", "str", "float", "list", "dict", "set", "tuple", "open", "super", "isinstance",
		"enumerate", "zip", "map", "filter", "sorted", "sum", "min", "max", "abs", "type", "object", "self":
		return editor.TokenFunction
	}
	return editor.TokenText
}

func mermaidTokens(line string, dst []editor.Token) []editor.Token {
	if strings.HasPrefix(strings.TrimSpace(line), "%%") {
		return append(dst, editor.Token{Kind: editor.TokenComment, End: len(line)})
	}
	var end int
	for start, r := range line {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			if end < start {
				dst = append(dst, mermaidWord(line[end:start], start))
			}
			end = start + len(string(r))
			kind := editor.TokenText
			if strings.ContainsRune("-:>|<", r) {
				kind = editor.TokenOperator
			}
			dst = append(dst, editor.Token{Kind: kind, End: end})
		}
	}
	if end < len(line) {
		dst = append(dst, mermaidWord(line[end:], len(line)))
	}
	return dst
}

func mermaidWord(word string, end int) editor.Token {
	kind := editor.TokenText
	switch word {
	case "flowchart", "graph", "sequenceDiagram", "stateDiagram", "classDiagram", "gantt", "pie", "erDiagram", "subgraph", "end", "participant", "Note", "loop", "alt", "else", "TD", "LR", "RL", "BT":
		kind = editor.TokenKeyword
	}
	return editor.Token{Kind: kind, End: end}
}
