// Package check holds the build's checks: palette contrast, and rules every
// generated page must follow.
package check

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// pair is a foreground and background token that must meet a contrast
// ratio. Targets follow the plan's accessibility baseline: body text aims
// for 7:1, other text needs 4.5:1, and borders and the focus ring need 3:1.
type pair struct {
	fg, bg string
	min    float64
}

var pairs = []pair{
	{"text", "bg", 7}, {"text", "surface", 7},
	{"muted", "bg", 4.5}, {"muted", "surface", 4.5},
	{"heading", "bg", 4.5}, {"heading", "surface", 4.5},
	{"link", "bg", 4.5}, {"link", "surface", 4.5},
	{"button_text", "button_fill", 4.5},
	{"border", "bg", 3}, {"border", "surface", 3},
	{"border_alt", "bg", 3}, {"border_alt", "surface", 3},
	{"focus", "bg", 3}, {"focus", "surface", 3},
}

var (
	blockRe = regexp.MustCompile(`(?s)([^{}]+)\{([^{}]*)\}`)
	themeRe = regexp.MustCompile(`data-theme="([a-z_]+)"`)
	tokenRe = regexp.MustCompile(`--color-([a-z_]+)\s*:\s*(#[0-9A-Fa-f]{6})\s*;`)
)

// Palette checks every scheme block in schemes.css. A block is a rule
// whose selector names html[data-theme="..."]. Each block must define
// every token in pairs, and each pair must meet its ratio.
//
// The system-light block (selector html:not([data-theme]), inside the
// prefers-color-scheme media query) repeats the light scheme for visitors
// who haven't picked one. CSS can't share the values, so it must match
// the light block token for token.
func Palette(css string) []error {
	var errs []error
	found := 0
	schemes := map[string]map[string]string{}
	var system map[string]string
	for _, m := range blockRe.FindAllStringSubmatch(css, -1) {
		tokens := map[string]string{}
		for _, tm := range tokenRe.FindAllStringSubmatch(m[2], -1) {
			tokens[tm[1]] = strings.ToUpper(tm[2])
		}
		if strings.Contains(m[1], ":not([data-theme])") {
			system = tokens
			continue
		}
		t := themeRe.FindStringSubmatch(m[1])
		if t == nil {
			continue
		}
		found++
		scheme := t[1]
		schemes[scheme] = tokens
		for _, p := range pairs {
			fg, ok1 := tokens[p.fg]
			bg, ok2 := tokens[p.bg]
			if !ok1 || !ok2 {
				errs = append(errs, fmt.Errorf("scheme %s: --color-%s or --color-%s is missing", scheme, p.fg, p.bg))
				continue
			}
			r := Contrast(fg, bg)
			if r < p.min {
				errs = append(errs, fmt.Errorf("scheme %s: %s on %s is %.2f:1, below %.1f:1", scheme, p.fg, p.bg, r, p.min))
			}
		}
	}
	if found == 0 {
		errs = append(errs, fmt.Errorf(`schemes.css: no html[data-theme="..."] block found`))
	}
	if system != nil {
		light, ok := schemes["light"]
		switch {
		case !ok:
			errs = append(errs, fmt.Errorf("schemes.css: system-light block but no light scheme"))
		case !sameTokens(system, light):
			errs = append(errs, fmt.Errorf("schemes.css: system-light block doesn't match the light scheme"))
		}
	}
	sort.Slice(errs, func(i, j int) bool { return errs[i].Error() < errs[j].Error() })
	return errs
}

// Contrast is the WCAG 2 contrast ratio of two #rrggbb colors.
func Contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func luminance(hex string) float64 {
	hex = strings.TrimPrefix(hex, "#")
	ch := func(i int) float64 {
		v, _ := strconv.ParseUint(hex[i:i+2], 16, 8)
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(0) + 0.7152*ch(2) + 0.0722*ch(4)
}

func sameTokens(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
