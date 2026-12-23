package ui

import (
	"encoding/csv"
	"strings"
)

// GridText writes a clipboard rectangle compatible with spreadsheet apps.
// Quoted tabs, quotes and line breaks stay inside their original cells.
func GridText(rows [][]string) string {
	var text strings.Builder
	writer := csv.NewWriter(&text)
	writer.Comma = '\t'
	// encoding/csv skips empty lines when reading. Quote a lone empty
	// field explicitly so blank rows survive a copy and paste round trip.
	for _, row := range rows {
		if len(row) == 1 && row[0] == "" {
			writer.Flush()
			text.WriteString("\"\"\n")
		} else {
			_ = writer.Write(row)
		}
	}
	writer.Flush()
	return strings.TrimSuffix(text.String(), "\n")
}

// ParseGridText accepts mixed-width rows, including unquoted plain text
// from other desktop editors. The final clipboard newline isn't an extra row.
func ParseGridText(text string) ([][]string, error) {
	if text == "" {
		return nil, nil
	}
	if !strings.Contains(text, "\"") {
		lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n"), "\n")
		rows := make([][]string, len(lines))
		for i, line := range lines {
			rows[i] = strings.Split(line, "\t")
		}
		return rows, nil
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = '\t'
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r.ReadAll()
}
