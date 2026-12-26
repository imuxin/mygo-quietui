package icon

// These drawings were constructed for this package on an 18-unit grid. The
// strokes, type outlines and file badges share the same round pen. Each path
// is parsed lazily on first use.
const svgStart = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18" stroke-linecap="round" stroke-linejoin="round">`

func outline(path string) string {
	return svgStart + `<path fill="none" stroke="currentColor" stroke-width="1.5" d="` + path + `"/></svg>`
}

func solid(path string) string {
	return svgStart + `<path fill="currentColor" d="` + path + `"/></svg>`
}

func originalGlyphs() map[Name]string {
	const (
		panel   = "M4.75 3.25h8.5q2 0 2 2v7.5q0 2-2 2h-8.5q-2 0-2-2v-7.5q0-2 2-2Z "
		page    = "M5.25 2.25h5.25l3.75 3.75v8.25q0 1.5-1.5 1.5h-7.5q-1.5 0-1.5-1.5V3.75q0-1.5 1.5-1.5Z M10.25 2.5v2.75q0 1 1 1H14 "
		head    = "M2.75 4.75v8.5M8.75 4.75v8.5M3 9h5.5 "
		lock    = "M4.75 8h8.5q1 0 1 1v5q0 1.25-1.25 1.25H5q-1.25 0-1.25-1.25V9q0-1 1-1Z M9 10.75v1.75 "
		box     = "M5 3.25h8q1.75 0 1.75 1.75v8q0 1.75-1.75 1.75H5q-1.75 0-1.75-1.75V5q0-1.75 1.75-1.75Z "
		pointer = "M3.25 2.5l11.5 6-5.25 1.25-2.25 5.5Z"
	)
	return map[Name]string{
		"align-justify": outline("M2.5 3.75h13M2.5 7.25h13M2.5 10.75h13M2.5 14.25h13"),
		// Database toolbar and field types.
		"field-filter": outline("M3 15 8.5 3 14 15 M5.25 10h6.5 M2 6.5h.2 M13 4h.2 M15.5 8h.2"),
		"field-groups": outline("M5 5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 1 1 3 0 M3.5 9v4 M7.5 3.25h8v3.5h-8z M7.5 10h8 M7.5 14h8"),
		"field-sort":   outline("M2 4l1.5-1v4 M2 7h3 M2 11q.25-1.5 1.75-1.25 2.5.5-1.75 4.5h3.25 M11.5 3v12 M8 11.5l3.5 3.5 3.5-3.5"),
		"row-height":   outline("M3.5 3h12 M3.5 15h12 M3.5 9h.1 M7.5 9h.1 M11.5 9h.1 M15.5 9h.1"),
		"ft-mail":      outline("M2 4h14v10H2z M2.5 4.5 9 10 15.5 4.5"),
		"ft-phone":     outline("M3 3l3-.5 1.5 4-2 1.5q1.5 3 4.5 4.5l1.5-2 4 1.5-.5 3Q4 17 3 3Z"),
		"ft-location":  outline("M9 16Q3.5 10 3.5 7.25a5.5 5.5 0 1 1 11 0Q14.5 10 9 16Z M11 7a2 2 0 1 1-4 0 2 2 0 1 1 4 0"),
		"ft-barcode":   outline("M2 4v10 M5 4v10 M7 4v10 M11 4v10 M14 4v10 M16 4v10"),
		"ft-progress":  outline("M9 2.5a6.5 6.5 0 1 0 6.5 6.5 M9 2.5V9h6.5 M12.5 3.5h.1 M14.5 5.5h.1"),
		"ft-currency":  outline("M4 3l5 6 5-6 M4.5 9h9 M4.5 12h9 M9 9v6"),
		"ft-clock":     outline("M15.5 9a6.5 6.5 0 1 1-13 0 6.5 6.5 0 1 1 13 0 M9 5v4l3 2"),
		"ft-id":        outline("M2 6h7 M2 12h7 M5 3l-2 12 M9 3 7 15 M12 6l2-1v8 M12 13h4"),
		"paint-roller": outline("M3 2.5h11.5v3.75H3z M14.5 4.5H16v4H9V11 M7.75 11h2.5v4.5h-2.5z"),
		"formula":      outline("M2.4 7.2H10M1.8 13.5C3 16.5 5.4 16.5 6.05 12.4L7.45 5.3C8.2 1.25 10.8 1.05 11.85 4.1M9.1 15.7C12.4 15.7 12.7 9.95 15.9 9.95M10 9.95C13.25 9.95 13.15 15.7 16 15.7"),
		"comment":      outline("M3.3 12.5a6.7 6.7 0 1 1 2.6 2.45L2.5 16l.8-3.5ZM6 7.5h6M6 10.5h4"),
		"clipboard":    outline("M6 3.75H3.5V16h11V3.75H12M6 2h6v3.5H6zM6 9h6M6 12h4"),
		"web":          outline("M2 9a7 7 0 1 0 14 0a7 7 0 1 0-14 0M2 9h14M9 2c-4 3-4 11 0 14c4-3 4-11 0-14"),
		"cloud":        outline("M5.25 14.5h7.5a3.75 3.75 0 0 0 .45-7.47A4.9 4.9 0 0 0 3.6 8.1a3.4 3.4 0 0 0 1.65 6.4Z"),
		// Shell, navigation and playback.
		"sidebar":       outline(panel + "M7.25 3.5v11M4.75 6h.25M4.75 9h.25"),
		"layout":        outline(panel + "M3 7.25h12M10.75 7.5v7"),
		"arrow-left":    outline("M15 9H3.25m4.5-4.5-4.5 4.5 4.5 4.5"),
		"arrow-right":   outline("M3 9h11.75m-4.5-4.5 4.5 4.5-4.5 4.5"),
		"chevron-up":    outline("M4.25 11.5 9 6.75l4.75 4.75"),
		"menu":          outline("M3 4.75h12M3 9h9M3 13.25h12"),
		"folder-plus":   outline("M2.5 13.5V5q0-1.5 1.5-1.5h3l2 2h4.5Q15 5.5 15 7v.75M2.75 13.25q0 1.25 1.5 1.25h4.25M9.75 12.5h6M12.75 9.5v6"),
		"bookmark":      outline("M5.5 2.75h7q1 0 1 1v11.5L9 12.5l-4.5 2.75V3.75q0-1 1-1Z"),
		"settings-gear": outline("M7.5 2.5h3l.5 1.75 1.5.75 1.75-.5 1.5 2.5-1.25 1.5v1.5l1.25 1.5-1.5 2.5-1.75-.5-1.5.75-.5 1.5h-3l-.5-1.5-1.5-.75-1.75.5-1.5-2.5L3.5 10V8.5L2.25 7l1.5-2.5L5.5 5 7 4.25Z M11.25 9a2.25 2.25 0 1 1-4.5 0 2.25 2.25 0 1 1 4.5 0Z"),
		"sliders":       outline("M2.5 5.25h3m3.5 0h6.5M2.5 12.75h7.25m3.5 0h2.25M9 5.25a1.75 1.75 0 1 1-3.5 0 1.75 1.75 0 1 1 3.5 0ZM13.25 12.75a1.75 1.75 0 1 1-3.5 0 1.75 1.75 0 1 1 3.5 0Z"),
		"moon":          outline("M13.5 11.5a5.75 5.75 0 0 1-7-8.25A6.5 6.5 0 1 0 15 11q-.75.4-1.5.5Z"),
		"sun":           outline("M12 9a3 3 0 1 1-6 0 3 3 0 1 1 6 0Z M9 2v1.5M9 14.5V16M2 9h1.5M14.5 9H16M4 4l1 1M13 13l1 1M4 14l1-1M13 5l1-1"),
		"previous":      outline("M4.25 4v10M13.75 3.75 6.25 9l7.5 5.25Z"),
		"next":          outline("M13.75 4v10M4.25 3.75 11.75 9l-7.5 5.25Z"),
		"restore":       outline("M3 8.25a6 6 0 1 1 .75 4.25M3 4.75v3.5h3.5M9 5.75V9l2 1.25"),
		"filter":        outline("M2.75 3.75h12.5l-5 5.75v4l-2.5 1v-5Z"),

		// Document blocks, editing and files.
		"heading-1":    outline(head + "M11.75 7.25 14 5.5v7.75M12 13.25h4"),
		"heading-2":    outline(head + "M11.5 7.5q.5-2.25 2.5-2.25 2.25 0 2.25 2.25 0 1.25-1.75 2.75l-3 3h4.75"),
		"heading-3":    outline(head + "M11.75 5.75q4.25-1.75 4.25 1.25 0 2-3.25 2 3.5 0 3.5 2.25 0 3-4.75 1.75"),
		"heading-4":    outline(head + "M15 13.25v-8l-4 5.25h5.25"),
		"heading-5":    outline(head + "M16 5.5h-4v3.25q4-1 4 2 0 3.5-4.5 2.25"),
		"heading-6":    outline(head + "M15.75 5.5q-4.25-.25-4.25 5 0 3 2.5 3a2.25 2.25 0 1 0 0-4.5q-1.5 0-2.5 1.75"),
		"paragraph":    outline("M3.25 4.75h11.5M3.25 9h11.5M3.25 13.25h7.25"),
		"braces":       outline("M6.75 2.75H6q-1.75 0-1.75 2v2Q4.25 9 2 9q2.25 0 2.25 2.25v2q0 2 1.75 2h.75M11.25 2.75H12q1.75 0 1.75 2v2Q13.75 9 16 9q-2.25 0-2.25 2.25v2q0 2-1.75 2h-.75"),
		"button":       outline("M4.5 5h9q2 0 2 2v4q0 2-2 2h-9q-2 0-2-2V7q0-2 2-2Z M7 9h4"),
		"columns-2":    outline("M4 3.25h2.5q1 0 1 1v9.5q0 1-1 1H4q-1 0-1-1v-9.5q0-1 1-1ZM11.5 3.25H14q1 0 1 1v9.5q0 1-1 1h-2.5q-1 0-1-1v-9.5q0-1 1-1Z"),
		"quote":        outline("M7 4.5Q3 6.25 3 10v2.25q0 1.25 1.25 1.25H6.5q1 0 1-1V10q0-1-1-1H3.25M14.75 4.5q-4 1.75-4 5.5v2.25q0 1.25 1.25 1.25h2.25q1 0 1-1V10q0-1-1-1H11"),
		"sigma":        outline("M14.25 5.5V3.75H4L9.5 9 4 14.25h10.25V12.5"),
		"type":         outline("M3 6V3.75h12V6M9 4v10M6.75 14.25h4.5"),
		"todo":         outline(box + "M5.75 9.25l2 2 4.25-4.5"),
		"list-ordered": outline("M2.5 4.5 4 3.75v4M2.75 7.75H5M2.5 11q.25-1 1.25-1 1.5 0 1.5 1.25 0 1-2.75 3h3M8 5.75h7.25M8 12.25h7.25"),
		"list-tree":    outline("M3.5 3.25v8.5q0 1.5 1.5 1.5h2M3.5 6h3.75M10 6h4.75M10 13.25h4.75"),
		"image":        outline(panel + "M3.25 12.5l3.75-4 4 3 2.25-2.25 2 2M11.75 6.5h.15"),
		"paperclip":    outline("M6 10.75l4.75-4.5a1.5 1.5 0 0 1 2 2.25l-6 5.5a3 3 0 0 1-4-4.5l6.75-6.25a4 4 0 0 1 5.5 5.75l-6 5.75"),
		"link":         outline("M7.5 6.5 9.75 4a3 3 0 0 1 4.5 4l-2 2.25M10.5 11.5 8.25 14a3 3 0 0 1-4.5-4l2-2.25M6.75 11.25l4.5-4.5"),
		"alarm-clock":  outline("M14.25 10a5.25 5.25 0 1 1-10.5 0 5.25 5.25 0 1 1 10.5 0ZM9 7v3l2 1M3 4.75l2.5-2M12.5 2.75l2.5 2M5.25 14l-.75 1.25M12.75 14l.75 1.25"),
		"timer":        outline("M14.25 10.25a5.25 5.25 0 1 1-10.5 0 5.25 5.25 0 1 1 10.5 0ZM7.25 2.5h3.5M9 2.75v2M13 6l1.5-1.5M9 10.25l2.25-2.5"),
		"palette":      outline("M15.25 8q0 2.25-2.5 2.25h-1q-1.5 0-1.5 1.25 0 .75.5 1.5.75 2.25-2 2.25A6.25 6.25 0 1 1 15.25 8Z M5.25 8.75h.2M7.5 5.75h.2M11.5 6h.2"),
		"doc-md":       outline(page + "M6 12.75v-4l1.5 2 1.5-2v4M11.5 9v3.75m-1-1 1 1 1-1"),
		"file-page":    outline(page),
		"file-fold":    outline("M4.75 3.25h4l4.5 4.5v6.5M8.75 3.5v3q0 1.5 1.5 1.5h3"),
		"file-g-audio": outline(page + "M8.25 12.25v-3l3-1v3M8.25 12.25q-1.5-.75-1.5.5 0 1 1.5.25Z M11.25 11.25q-1.5-.75-1.5.5 0 1 1.5.25Z"),
		"file-g-code":  outline(page + "M7.75 8.75 5.75 11l2 2M10.25 8.75l2 2.25-2 2"),
		"file-g-excel": outline(page + "M7.25 8.75l3.75 4.5M11 8.75l-3.75 4.5"),
		"file-g-image": outline(page + "M5.75 12.75l2.75-3.25 2 2 1.25-1.25M10.75 8.5h.15"),
		"file-g-pdf":   outline(page + "M6.25 13q2.5-3 3-5 .25-1 0-1.25-.75-.25-.75.75 0 3 3 4.25 1.25.5.75-.5-.75-1.5-6 1.75Z"),
		"file-g-ppt":   outline(page + "M7.75 13.25V8.5H10a1.5 1.5 0 0 1 0 3H8"),
		"file-g-text":  outline(page + "M6.5 9h5M6.5 11.5h5M6.5 14h2.75"),
		"file-g-video": outline(page + "M7.5 8.5v5l4-2.5Z"),
		"file-g-word":  outline(page + "M6 8.75l1.5 4.25 1.5-2.75L10.5 13 12 8.75"),
		"file-g-zip":   outline(page + "M7 3v1h1.5v1.75H7V7.5h1.5v1.75H7v1.5M7 10.75h2v2H7Z"),

		// Tables and database views.
		"table":        outline(panel + "M3 7.25h12M7.75 3.5v11M3 11h12"),
		"database":     outline("M15 5c0 1.5-2.75 2.75-6 2.75S3 6.5 3 5s2.75-2.75 6-2.75S15 3.5 15 5Z M3 5v7.75c0 1.5 2.75 2.75 6 2.75s6-1.25 6-2.75V5M3 9c0 1.5 2.75 2.75 6 2.75s6-1.25 6-2.75"),
		"table-import": outline("M8.25 14.25H4.5q-1.75 0-1.75-1.75V5q0-1.75 1.75-1.75h8q1.75 0 1.75 1.75v1.5M3 7.25h8.25M7.25 7.5v6.5M13 9v6.25m-2.5-2.5 2.5 2.5 2.5-2.5"),
		"column-add":   outline("M9.5 14.5h-5q-1.5 0-1.5-1.5V5q0-1.5 1.5-1.5h5q1.5 0 1.5 1.5v2M6.75 3.75v10.5M10 10.75h5.5M12.75 8v5.5"),
		"row-add":      outline("M14.5 8.25V5q0-1.5-1.5-1.5H4.5Q3 3.5 3 5v5q0 1.5 1.5 1.5h3.25M3.25 7.5h11M10 13h5.5M12.75 10.25v5.5"),

		// Board chrome and tools.
		"frame":        outline("M5.25 2.25v13.5M12.75 2.25v13.5M2.25 5.25h13.5M2.25 12.75h13.5"),
		"pointer":      outline(pointer),
		"hand":         outline("M6.5 9.25V4.5a1.25 1.25 0 0 1 2.5 0v3.75-5a1.25 1.25 0 0 1 2.5 0v5-3.75a1.25 1.25 0 0 1 2.5 0v4.75-2a1 1 0 0 1 2 0v3.5q0 4.5-4.25 4.5H9q-2 0-3.25-1.75l-3-4a1.25 1.25 0 0 1 1.75-1.75Z"),
		"eraser":       outline("M3.25 9.25 9.5 3q.75-.75 1.5 0l3.5 3.5q.75.75 0 1.5l-6.25 6.25H6L3.25 11q-.75-.75 0-1.75Z M6 6.5l5 5M9 14.25h6.25"),
		"lasso":        outline("M4.75 11c-3.5-2.25-2.25-6.25 1.25-7.5 4.5-1.75 10 .75 9.25 4.25-.5 3-5 4.75-8.5 3.75M6.75 11.5q-1.5-2-2.5-.75-1 1.5 1.25 2 2 .5 2 1.25t-2 1.5"),
		"shape-circle": outline("M15 9A6 6 0 1 1 3 9a6 6 0 1 1 12 0Z"),
		"shape-square": outline(box),
		"shape-line":   outline("M3.25 14.25 14.75 3.75"),
		"sticky-note":  outline("M4.75 2.75h8.5q1.5 0 1.5 1.5v6l-4.5 5H4.75q-1.5 0-1.5-1.5v-9.5q0-1.5 1.5-1.5Z M10 15v-3.5q0-1.25 1.25-1.25h3.25M6 6.25h5.5"),
		"whiteboard":   outline("M3.5 3.5h11v8.25h-11Z M9 12v3.5M5.75 15.25h6.5M6 9l2-2 2 1.5 2-2.25"),
		"layer-front":  outline("M3 7h8v8H3Z M7.25 4.75V3h7.5v7.5h-1.5"),
		"lock":         outline(lock + "M6 7.75v-2a3 3 0 0 1 6 0v2"),
		"lock-open":    outline(lock + "M6 7.75v-2a3 3 0 0 1 5.75-1.25"),

		// Board property choices, distinct from text alignment and editor actions.
		"excalidraw/align-bottom":            outline("M2.75 14.75h12.5M4.5 11.5v-7h3v7ZM10.5 11.5V7h3v4.5Z"),
		"excalidraw/align-left":              outline("M3.25 2.75v12.5M6.25 4.5h7v3h-7ZM6.25 10.5h4.5v3h-4.5Z"),
		"excalidraw/align-right":             outline("M14.75 2.75v12.5M11.75 4.5h-7v3h7ZM11.75 10.5h-4.5v3h4.5Z"),
		"excalidraw/align-top":               outline("M2.75 3.25h12.5M4.5 6.5v7h3v-7ZM10.5 6.5V11h3V6.5Z"),
		"excalidraw/center-horizontally":     outline("M9 2v2M4 4.5h10v3H4ZM9 8v2M6 10.5h6v3H6ZM9 14v2"),
		"excalidraw/center-vertically":       outline("M2 9h2M4.5 4v10h3V4ZM8 9h2M10.5 6v6h3V6ZM14 9h2"),
		"excalidraw/distribute-horizontally": outline("M2.75 3.5v11M15.25 3.5v11M6 6h2v6H6ZM10.25 7h2v4h-2Z"),
		"excalidraw/distribute-vertically":   outline("M3.5 2.75h11M3.5 15.25h11M6 6h6v2H6ZM7 10.25h4v2H7Z"),
		"excalidraw/bring-forward":           outline("M3 7h7v7H3ZM8 4h5v5h-.75M12.25 12.75l2-2 2 2M14.25 10.75v4.5"),
		"excalidraw/send-backward":           outline("M8 3h7v7H8ZM5.75 7.25H3V14h6.75v-1.75M12 13.5l2 2 2-2M14 11v4.5"),
		"excalidraw/send-to-back":            outline("M7 3h8v8H7ZM4.75 7.25H3v7.5h7.5v-1.5"),
		"excalidraw/arrow-elbow":             outline("M3.25 14v-8h11m-3.25-3.25L14.25 6l-3.25 3.25"),
		"excalidraw/arrow-sharp":             outline("M3.25 14l5-8h6m-3.25-3.25L14.25 6l-3.25 3.25"),
		"excalidraw/arrow-round":             outline("M3.25 14Q4 6 13.75 6m-3-3.25L14 6l-3.25 3.25"),
		"excalidraw/arrow-filled":            solid("M2.5 7.5H10V3.75L16 9l-6 5.25V10.5H2.5Z"),
		"excalidraw/diamond-filled":          solid("M8.25 2.25q.75-.75 1.5 0l6 6q.75.75 0 1.5l-6 6q-.75.75-1.5 0l-6-6q-.75-.75 0-1.5Z"),
		"excalidraw/ellipse-filled":          solid("M15 9A6 6 0 1 1 3 9a6 6 0 1 1 12 0Z"),
		"excalidraw/rectangle-filled":        solid(box),
		"excalidraw/selection-filled":        solid(pointer),
		"excalidraw/line-filled":             outline("M4 14 14 4M2.75 12.75l2.5 2.5M12.75 2.75l2.5 2.5"),
		"excalidraw/line-editor":             outline("M4.25 12.75 13 5M2.5 12.25h2.75V15H2.5ZM12.5 3h2.75v2.75H12.5Z"),
		"excalidraw/slash":                   outline("M5 15 12.75 3"),
		"excalidraw/dots":                    outline("M9 3.5v.4M9 8.75v.4M9 14v.4"),
		"excalidraw/edge-round":              outline("M3 14.75V10q0-6.75 6.75-6.75H15"),
		"excalidraw/edge-sharp":              outline("M3 14.75V3.25h12"),
		"excalidraw/freedraw":                outline("M2.5 12.25q3.5-8.5 6-8.5 2 0 .25 5.5-2.5 7.25 1.25 3.25L13 9q2-2 2.75.5"),
		"excalidraw/group":                   outline("M2.5 6V3h3M12.5 3h3v3M15.5 12v3h-3M5.5 15h-3v-3M5.5 6h4v4h-4ZM10 10h2.5v2.5H10Z"),
		"excalidraw/ungroup":                 outline("M2.5 3h6v6h-6ZM10.5 10.5h5v5h-5ZM11.25 6.75l3.25-3.25M12 3.5h2.5V6M6.75 11.5l-3.25 3M3.5 12v2.5H6"),
		"excalidraw/font-family-code":        outline("M5.75 6.25 3 9l2.75 2.75M12.25 6.25 15 9l-2.75 2.75M10.5 4l-3 10"),
		"excalidraw/font-family-heading":     outline("M4 4v10M12.5 4v10M4.25 9h8M2.75 4h2.5M11.25 4h2.5M2.75 14h2.5M11.25 14h2.5"),
		"excalidraw/font-family-normal":      outline("M3.25 13.5 7 4.5l3.75 9M4.75 10.25h4.5M12.25 8.75q2.75-1.25 2.75 1v3.75M15 10.5q-3.25-.5-3.25 1.5 0 2.5 3.25.5"),
		"excalidraw/font-size-small":         outline("M6.75 12 9 6l2.25 6M7.75 10.25h2.5"),
		"excalidraw/font-size-medium":        outline("M6 13 9 5l3 8M7.25 10.5h3.5"),
		"excalidraw/font-size-large":         outline("M5 14.25 9 3.75l4 10.5M6.5 11h5"),
		"excalidraw/font-size-extra-large":   outline("M3.75 15.5 9 2.5l5.25 13M5.5 11.5h7"),
		"excalidraw/stroke-style-dashed":     outline("M2.75 9h2.5M8 9h2.5M13.25 9h2"),
		"excalidraw/stroke-style-dotted":     outline("M3.25 9h.01M7 9h.01M10.75 9h.01M14.5 9h.01"),
		"excalidraw/stroke-width-bold":       solid("M4 7.75h10a1.25 1.25 0 0 1 0 2.5H4a1.25 1.25 0 0 1 0-2.5Z"),
		"excalidraw/stroke-width-extra-bold": solid("M4.75 7h8.5a2 2 0 0 1 0 4h-8.5a2 2 0 0 1 0-4Z"),
	}
}
