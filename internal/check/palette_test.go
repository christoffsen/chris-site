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

// The committed schemes (approved dark, provisional light) must pass.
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

func TestPaletteSystemLight(t *testing.T) {
	light := `--color-bg: #FFFFFF; --color-surface: #FFFFFF;
  --color-text: #000000; --color-muted: #000000; --color-heading: #000000;
  --color-link: #000000; --color-border: #000000; --color-border_alt: #000000;
  --color-focus: #000000; --color-button_fill: #000000; --color-button_text: #FFFFFF;`
	css := `html[data-theme="light"] {` + light + `}
@media (prefers-color-scheme: light) { html:not([data-theme]) {` + light + `} }`
	if errs := Palette(css); len(errs) > 0 {
		t.Fatalf("matching blocks failed: %v", errs)
	}
	drift := css[:strings.Index(css, "@media")] + strings.Replace(css[strings.Index(css, "@media"):], "--color-bg: #FFFFFF", "--color-bg: #FEFEFE", 1)
	if errs := Palette(drift); len(errs) != 1 || !strings.Contains(errs[0].Error(), "doesn't match") {
		t.Fatalf("want one mismatch error, got %v", errs)
	}
}
