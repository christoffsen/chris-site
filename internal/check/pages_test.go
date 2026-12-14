package check

import (
	"strings"
	"testing"
)

func built(p string) bool {
	return p == "index.html" || p == "css/main.0123abcd.css"
}

func page(head, body string) string {
	return `<!DOCTYPE html>
<html lang="en-CA">
<head><meta charset="utf-8"><title>t</title>` + head + `</head>
<body><h1>Title</h1>` + body + `</body>
</html>`
}

func TestPageGood(t *testing.T) {
	html := page(`<link rel="stylesheet" href="/css/main.0123abcd.css">`,
		`<a href="#main">Skip</a>
<main id="main"><h2>A</h2><h3>B</h3><h2>C</h2>
<p><a href="/">Home</a> <a href="https://example.com/">Out</a> <a href="mailto:a@example.com">Mail</a></p>
<img src="/css/main.0123abcd.css" alt="">
<label>Name <input name="n"></label>
<label for="e">Email</label><input id="e" name="e">
<button aria-label="Close"><svg aria-hidden="true"></svg></button>
<br><hr>
</main>`)
	if errs := Page(html, built); len(errs) > 0 {
		t.Fatal(errs)
	}
}

func TestPageBad(t *testing.T) {
	cases := []struct{ name, html, want string }{
		{"style element", page(`<style>p{}</style>`, ""), "<style>"},
		{"style attribute", page("", `<p style="color:red">x</p>`), "inline style"},
		{"event handler", page("", `<p onclick="x()">x</p>`), "inline onclick"},
		{"inline script", page(`<script>alert(1)</script>`, ""), "without src"},
		{"no lang", strings.Replace(page("", ""), ` lang="en-CA"`, "", 1), "no lang"},
		{"img without alt", page("", `<img src="/index.html">`), "no alt"},
		{"two h1", page("", `<h1>Again</h1>`), "2 <h1>"},
		{"skipped level", page("", `<h3>Too deep</h3>`), "jumps from <h1> to <h3>"},
		{"duplicate id", page("", `<p id="a">1</p><p id="a">2</p>`), `"a" is used 2 times`},
		{"unlabeled input", page("", `<input name="q">`), "has no label"},
		{"empty link", page("", `<a href="/"></a>`), "no text or aria-label"},
		{"missing page", page("", `<a href="/cv/">CV</a>`), "nothing is built at /cv/"},
		{"relative link", page("", `<a href="cv.html">CV</a>`), "must start with /"},
		{"http link", page("", `<a href="http://example.com/">x</a>`), `scheme "http"`},
		{"protocol-relative", page("", `<a href="//example.com/">x</a>`), "protocol-relative"},
		{"javascript link", page("", `<a href="javascript:x()">x</a>`), `scheme "javascript"`},
		{"dangling fragment", page("", `<a href="#nowhere">x</a>`), "#nowhere"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := Page(c.html, built)
			for _, e := range errs {
				if strings.Contains(e.Error(), c.want) {
					return
				}
			}
			t.Fatalf("want an error containing %q, got %v", c.want, errs)
		})
	}
}
