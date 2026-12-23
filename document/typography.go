package document

// Typography is the text geometry of one Quiet document theme. The zero
// value selects Feishu. The palette stays bound to the surrounding scope.
type Typography struct {
	body, line, gap, width float32
	title                  headingMetrics
	headings               [9]headingMetrics
}

// Values from quiet-md/assets/themes/*.css. Obsidian's em lengths are
// resolved against its 16-point body size.
func FeishuTypography() Typography {
	return Typography{16, 26, 8, 820, headingMetrics{size: 34, height: 55.25, weight: 500}, [9]headingMetrics{
		{26, 36.4, 26, 10, 500}, {22, 30.8, 22, 8, 500}, {20, 28, 20, 8, 500}, {18, 25.2, 18, 8, 500}, {16, 26, 18, 8, 500},
		{16, 26, 16, 8, 500}, {16, 26, 16, 8, 500}, {16, 26, 16, 8, 500}, {16, 26, 16, 8, 500},
	}}
}
func CraftTypography() Typography {
	t := Typography{body: 15, line: 22, gap: 13, width: 820, title: headingMetrics{size: 34, height: 55.25, weight: 700}}
	for i := range t.headings {
		t.headings[i] = headingStyle(i + 1)
	}
	return t
}
func NotionTypography() Typography {
	return Typography{16, 24, 8, 708, headingMetrics{size: 40, height: 48, weight: 700}, [9]headingMetrics{
		{30, 39, 32, 4, 600}, {24, 31, 22, 4, 600}, {20, 26, 16, 4, 600}, {18, 27, 12, 4, 600},
		{16, 24, 8, 4, 600}, {16, 24, 8, 4, 600}, {16, 24, 8, 4, 600}, {16, 24, 8, 4, 600}, {16, 24, 8, 4, 600},
	}}
}
func ObsidianTypography() Typography {
	return Typography{16, 24, 16, 700, headingMetrics{size: 28.832, height: 34.5984, weight: 700}, [9]headingMetrics{
		{28.832, 34.5984, 32, 12, 700}, {25.632, 30.7584, 28, 10, 600}, {22.784, 29.6192, 24, 8, 600}, {20.256, 28.3584, 20, 8, 600},
		{18, 27, 18, 8, 600}, {16, 24, 16, 8, 600}, {16, 24, 16, 8, 600}, {16, 24, 16, 8, 600}, {16, 24, 16, 8, 600},
	}}
}
func (r renderer) heading(level int) headingMetrics {
	if r.reader == nil {
		return headingStyle(level)
	}
	return r.reader.Typography.headings[min(9, max(1, level))-1]
}
