package check

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestContrast(t *testing.T) {
	cases := []struct {
		a, b string
		want float64
	}{
		{"#000000", "#FFFFFF", 21},
		{"#FFFFFF", "#FFFFFF", 1},
		{"#777777", "#FFFFFF", 4.48},
	}
	for _, c := range cases {
		if got := Contrast(c.a, c.b); math.Abs(got-c.want) > 0.01 {
			t.Errorf("Contrast(%s, %s) = %.2f, want %.2f", c.a, c.b, got, c.want)
		}
	}
}

// The approved dark scheme must pass as committed.
func TestPaletteRepoSchemes(t *testing.T) {
	b, err := os.ReadFile("../../static/css/schemes.css")
	if err != nil {
		t.Fatal(err)
	}
	if errs := Palette(string(b)); len(errs) > 0 {
		t.Fatal(errs)
	}
}

func TestPaletteFailures(t *testing.T) {
	scheme := func(text string) string {
		return `html[data-theme="test"] {
  --color-bg: #000000; --color-surface: #000000;
  --color-text: ` + text + `; --color-muted: #FFFFFF; --color-heading: #FFFFFF;
  --color-link: #FFFFFF; --color-border: #FFFFFF; --color-border_alt: #FFFFFF;
  --color-focus: #FFFFFF; --color-button_fill: #FFFFFF; --color-button_text: #000000;
}`
	}
	if errs := Palette(scheme("#FFFFFF")); len(errs) > 0 {
		t.Fatalf("good scheme failed: %v", errs)
	}
	errs := Palette(scheme("#555555"))
	if len(errs) != 2 || !strings.Contains(errs[0].Error(), "text on") {
		t.Fatalf("want two low-contrast text errors, got %v", errs)
	}
	if errs := Palette(`:root { --color-bg: #000000; }`); len(errs) != 1 {
		t.Fatalf("want an error for no scheme block, got %v", errs)
	}
	if errs := Palette(`html[data-theme="x"] { --color-bg: #000000; }`); len(errs) == 0 {
		t.Fatal("want errors for missing tokens")
	}
}
