package token

import "testing"

func TestParseColor(t *testing.T) {
	for _, test := range []struct{ input, hex string }{
		{"#f08", "#ff0088"}, {"#AbC8", "#aabbcc88"}, {" #0E1115 ", "#0e1115"}, {"#01020304", "#01020304"},
		{" BlanchedAlmond ", "#ffebcd"}, {"transparent", "#00000000"}, {"Rebeccapurple", "#663399"},
		{"rGb(100% 1.25e2 0 / 50%)", "#ff7d0080"}, {"rgba(300, -6, 16, .2)", "#ff001033"},
		{"hsla(-.5turn, 100%, 50%, 40%)", "#00ffff66"}, {"hsl(100grad 100% 50%)", "#80ff00"},
		{"color(srgb .25 50% 1 / .75)", "#4080ffbf"}, {"oklch(.5 0 12rad)", "#636363"},
	} {
		c, err := ParseColor(test.input)
		if err != nil || c.HexString() != test.hex {
			t.Errorf("ParseColor(%q) = %v (%s), %v; want %s", test.input, c, c.HexString(), err, test.hex)
		}
	}
	c, err := ParseColor("oklch(70% 50% -30deg / 30%)")
	if err != nil || c != OKLCHA(0.7, 0.2, 330, 0.3) {
		t.Fatalf("lost OKLCH coordinates: %+v, %v", c, err)
	}
	if r, g, b, a := OKLCHA(0.62795536, 0.25768331, 29.233885, 0.25).ToSRGB(); [4]byte{r, g, b, a} != [4]byte{255, 0, 0, 64} {
		t.Errorf("red primary in OKLCH projected to %v", [4]byte{r, g, b, a})
	}
}

func TestMalformedColorsReturnErrors(t *testing.T) {
	for _, s := range []string{"", "missing", "#", "#1", "#faabag", "#123456789", "currentColor", "rgb(1 2)",
		"rgb(1,2,3,)", "rgb(1,2,3/0.2)", "rgb(1,2 3,4)", "rgba(1 2 3/0.5/2)", "rgba(1 2 3/)",
		"hsl(2 1 1)", "rgb(0x1p0 0 0)", "oklch(50%,.2,120)", "oklch(.5 nan 2)", "oklch(.5 .1 1e90)",
		"oklch(.5 .2 0 / -Inf)", "color(display-p3 1 1 1)", "rgb(3 6 9) suffix", "color-srgb(1 1 1)"} {
		if _, err := ParseColor(s); err == nil {
			t.Errorf("accepted malformed color %q", s)
		}
	}
}
