package document

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestPythonSyntax(t *testing.T) {
	for _, tc := range []struct {
		name string
		look *token.Theme
	}{
		{"Craft light", preset.Light()}, {"Craft dark", preset.Dark()},
		{"Feishu light", preset.WithFeishuCodeBlocks(preset.Light())}, {"Feishu dark", preset.WithFeishuCodeBlocks(preset.Dark())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			look := tc.look.Clone()
			s := &look.Colors.Syntax
			s.Literal = token.RGB(120, 10, 50) // The stock number and literal inks coincide.
			keyword, function, literal := theme.Color(s.Keyword), theme.Color(s.Function), theme.Color(s.Literal)
			number, str, comment := theme.Color(s.Number), theme.Color(s.String), theme.Color(s.Comment)
			ink := theme.Color(look.Colors.ResolvedCodeBlock().Text)

			type run struct {
				text  string
				color style.Color
			}
			rows := []struct {
				source string
				paint  []run
			}{
				{`from jobs import Worker`, []run{{"from", keyword}, {"import", keyword}}},
				{`@jobs.before`, nil},
				{`class 工坊:`, []run{{"class", keyword}, {"工坊", function}}},
				{`    async def résumé(self, item: str = None):`, []run{{"async", keyword}, {"def", keyword}, {"résumé", function}, {"self", function}, {"str", function}, {"None", literal}}},
				{`        if isinstance(item, Worker) and True:`, []run{{"if", keyword}, {"isinstance", function}, {"and", keyword}, {"True", literal}}},
				{`            batch = Worker(item.normalize()).pending[0xF + 1_2.5]`, []run{{"0xF", number}, {"1_2.5", number}}},
				{`            text = f"{len(batch)} #{item}"`, []run{{`f"{len(batch)} #{item}"`, str}}},
				{`            doc = '''for def # text`, []run{{`'''for def # text`, str}}},
				{"", nil},
				{`print(False)''' + "escaped \"#\""  # 注释`, []run{{`print(False)'''`, str}, {`"escaped \"#\""`, str}, {"# 注释", comment}}},
				{`            more = "continued \`, []run{{`"continued \`, str}}},
				{`# still a string"; print(True)`, []run{{`# still a string"`, str}, {"print", function}, {"True", literal}}},
				{`        match item:`, []run{{"match", keyword}}},
				{`            case False: return list(map(str, ()))`, []run{{"case", keyword}, {"False", literal}, {"return", keyword}, {"list", function}, {"map", function}, {"str", function}}},
				{`        return bool(Widget()) or NotImplemented`, []run{{"return", keyword}, {"or", keyword}}},
			}
			lines := make([]string, len(rows))
			for i, row := range rows {
				lines[i] = row.source
			}
			for i, spans := range highlightCodeSpans(look, "Py", lines, ink) {
				var source strings.Builder
				var paint []run
				previous := ink
				for _, span := range spans {
					if span.text == "" {
						continue
					}
					source.WriteString(span.text)
					if span.italic != (span.color == comment) {
						t.Errorf("line %d: %q italic = %v", i+1, span.text, span.italic)
					}
					if span.color != ink {
						if span.color == previous {
							paint[len(paint)-1].text += span.text
						} else {
							paint = append(paint, run{span.text, span.color})
						}
					}
					previous = span.color
				}
				if source.String() != lines[i] || !slices.Equal(paint, rows[i].paint) {
					t.Errorf("line %d: %q painted %v, want %q with %v", i+1, source.String(), paint, lines[i], rows[i].paint)
				}
			}
		})
	}
}
