package icon

import (
	"sync"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// InsertGlyph uses the editor's denser 18-unit outlines in the insert menu.
// Keep these locally drawn variants out of the global icon aliases: e.g.
// the editor uses an fx mark, while a math toolbar can still request sigma.
func InsertGlyph(name Name, size float32, ink s.Color) mygo.Element {
	if load := insertOutlines[name]; load != nil {
		glyph := mygo.Icon(load()).Style(s.Width(size), s.Height(size))
		if ink.IsSet() {
			glyph.Style(s.TextColor(ink))
		}
		return glyph
	}
	return Glyph(name, size, ink)
}

func insertPath(path string) func() *mygo.SVG {
	return sync.OnceValue(func() *mygo.SVG { return mygo.MustParseSVG([]byte(outline(path))) })
}

const insertH = "M1.5 4.65V13.35M8 4.65V13.35M1.5 9H8 "

var insertOutlines = map[Name]func() *mygo.SVG{
	"heading-1":     insertPath("M2.5 4.65V13.35M9 4.65V13.35M2.5 9H9 M12 6.7 15.1 4.7V13.35"),
	"heading-2":     insertPath(insertH + "M10.9 6.6C11.4 3.8 16.8 3.8 16.6 6.95C16.4 9.7 11 9.3 10.85 13.3H16.6"),
	"heading-3":     insertPath(insertH + "M10.9 4.7H16.5L13 8.3C18.4 7.7 17.1 15.5 10.9 12.8"),
	"heading-4":     insertPath(insertH + "M13.5 4.5 10.6 10.15H16.9M15 8.1V13.4"),
	"heading-5":     insertPath(insertH + "M16.5 4.7H11.4L11 8.9C17.9 5.85 18.1 15.65 10.7 12.8"),
	"list-ordered":  insertPath("M2 3.5 4.35 2V8M1.9 12Q2.2 10.35 4 10.35C6.5 10.35 6.35 12.75 4.9 13.9L2 16H6M9 5H16M9 13H16"),
	"list":          insertPath("M8.5 4H15.75M8.5 7.5H15.75M8.5 11H15.75M8.5 14.5H15.75M5.75 4A1.75 1.75 0 1 1 2.25 4A1.75 1.75 0 1 1 5.75 4M5.75 11A1.75 1.75 0 1 1 2.25 11A1.75 1.75 0 1 1 5.75 11"),
	"quote":         insertPath("M2.2 10.5H15.8M2.2 14.1H15.8M11.9 3.2H16M11.9 6.9H16M5 3.15Q2.2 3.15 2.2 6.9H4.4V5.75H2.6M9.8 3.15Q7 3.15 7 6.9H9.2V5.75H7.4"),
	"link":          insertPath("M4.6 9.2 3.2 7.8C-.1 4.5 4.7-.3 8 3L10.3 5.3Q12.7 7.7 10.2 10.2M13.4 8.8 14.8 10.2C18.1 13.5 13.3 18.3 10 15L7.7 12.7Q5.3 10.3 7.8 7.8"),
	"image":         insertPath("M4.6 2.7H13.4Q15.3 2.7 15.3 4.6V13.4Q15.3 15.3 13.4 15.3H4.6Q2.7 15.3 2.7 13.4V4.6Q2.7 2.7 4.6 2.7ZM7.9 15.1 15.1 7.4M2.9 13.55 6.2 10.1 9.9 13M7.5 6.9A.65.65 0 1 1 6.2 6.9A.65.65 0 1 1 7.5 6.9"),
	"paperclip":     insertPath("M14.1 6V12A5.1 5.1 0 0 1 3.9 12V4.95A3.35 3.35 0 0 1 10.6 4.95V12A1.6 1.6 0 0 1 7.4 12V5.65"),
	"table":         insertPath("M4 2.8H14Q16.2 2.8 16.2 5V13Q16.2 15.2 14 15.2H4Q1.8 15.2 1.8 13V5Q1.8 2.8 4 2.8ZM2 6.9H16M2 11.1H16M6 3V15"),
	"columns-2":     insertPath("M4 2.8H6.1Q7.25 2.8 7.25 4V14Q7.25 15.2 6.1 15.2H4Q2.8 15.2 2.8 14V4Q2.8 2.8 4 2.8ZM11.9 2.8H14Q15.2 2.8 15.2 4V14Q15.2 15.2 14 15.2H11.9Q10.75 15.2 10.75 14V4Q10.75 2.8 11.9 2.8Z"),
	"sigma":         insertPath("M2.4 7.2H10M1.8 13.5C3 16.5 5.4 16.5 6.05 12.4L7.45 5.3C8.2 1.25 10.8 1.05 11.85 4.1M9.1 15.7C12.4 15.7 12.7 9.95 15.9 9.95M10 9.95C13.25 9.95 13.15 15.7 16 15.7"),
	"button":        insertPath("M7.2 10H3.5Q2 10 2 8.5V5.3Q2 3.8 3.5 3.8H14.5Q16 3.8 16 5.3V7.45M9.1 8.8 16.1 11.1 12.85 12.4 11.5 15.65Z"),
	"copy":          insertPath("M7 2.5H14Q16 2.5 16 4.5V10.5Q16 12.5 14 12.5H7Q5 12.5 5 10.5V4.5Q5 2.5 7 2.5ZM2 6.5V13Q2 15 4 15H11.5"),
	"chevron-right": insertPath("M6 2.9 12 9 6 15.1"),
	"timer":         insertPath("M15.2 10A6.2 6.2 0 1 1 2.8 10A6.2 6.2 0 1 1 15.2 10M6.6 1.6H11.4M9 1.6V3.8M13.7 5.4 15.8 3.4M9 10 6.75 7.75"),
}
