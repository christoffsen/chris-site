package build

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Builds the repository's own content, so a broken template, stylesheet or
// content file fails the tests as well as the build.
func TestRunRepo(t *testing.T) {
	out := t.TempDir()
	if err := Run("../..", out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html := string(b)

	css := regexp.MustCompile(`href="/(css/main\.[0-9a-f]{8}\.css)"`).FindStringSubmatch(html)
	if css == nil {
		t.Fatal("index.html doesn't link a hashed main.css")
	}
	sheet, err := os.ReadFile(filepath.Join(out, css[1]))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(sheet), "@layer reset, tokens, schemes, layout, components;") {
		t.Error("main.css doesn't start with the layer order")
	}
	font := regexp.MustCompile(`url\("/(fonts/ibm_plex_mono_bold\.[0-9a-f]{8}\.woff2)"\)`).FindStringSubmatch(string(sheet))
	if font == nil {
		t.Fatal("main.css doesn't point at the hashed title font")
	}
	if _, err := os.Stat(filepath.Join(out, font[1])); err != nil {
		t.Error(err)
	}
	if !strings.Contains(html, `href="/`+font[1]+`"`) {
		t.Error("the title font isn't preloaded at its hashed path")
	}
	if _, err := os.Stat(filepath.Join(out, "fonts", "OFL.txt")); err != nil {
		t.Error("the font license isn't copied: ", err)
	}
	sm, err := os.ReadFile(filepath.Join(out, "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sm), "<url><loc>https://celder.ca/</loc></url>") {
		t.Errorf("sitemap.xml doesn't list the home page:\n%s", sm)
	}
	if strings.Contains(string(sm), "404") {
		t.Errorf("sitemap.xml lists the 404 page:\n%s", sm)
	}

	nf, err := os.ReadFile(filepath.Join(out, "404.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<title>Page not found – ", "Page not found</h2>", `<a href="/">`, "/css/main."} {
		if !strings.Contains(string(nf), want) {
			t.Errorf("404.html is missing %q", want)
		}
	}
	if strings.Contains(string(nf), "projects_heading") {
		t.Error("404.html includes the home page's sections")
	}
}

func TestSiteURL(t *testing.T) {
	if err := (Site{URL: "https://celder.ca"}).validate(); err != nil {
		t.Error(err)
	}
	for _, bad := range []string{"", "http://celder.ca", "https://celder.ca/", "https://celder.ca/x", "https://celder.ca?q", "https://a@celder.ca", "celder.ca"} {
		if err := (Site{URL: bad}).validate(); err == nil {
			t.Errorf("url %q allowed", bad)
		}
	}
}

func TestSitemapEscapes(t *testing.T) {
	got := string(sitemap("https://x.ca", []string{"/a&b"}))
	if !strings.Contains(got, "<loc>https://x.ca/a&amp;b</loc>") {
		t.Errorf("sitemap didn't escape: %s", got)
	}
}

func TestSafeOut(t *testing.T) {
	root := t.TempDir()
	for _, bad := range []string{root, filepath.Dir(root), "/"} {
		if err := safeOut(root, bad); err == nil {
			t.Errorf("safeOut(%q) allowed", bad)
		}
	}
	if err := safeOut(root, filepath.Join(root, "dist")); err != nil {
		t.Error(err)
	}
}

func TestValidate(t *testing.T) {
	ok := Entry{Title: "T", Org: "O", Start: "2020-01", End: "2021-02"}
	endOnly := Entry{Title: "T", Org: "O", End: "2021-02"}
	grouped := Entry{Title: "T", Org: "O", Start: "2020-01", Groups: []PointGroup{{Name: "G", Points: []string{"p"}}}}
	if err := (CV{Experience: []Entry{ok, grouped}, Education: []Entry{endOnly}}).validate(); err != nil {
		t.Fatal(err)
	}
	bad := map[string]Entry{
		"no org":      {Title: "T", Start: "2020-01"},
		"bad start":   {Title: "T", Org: "O", Start: "2020"},
		"bad end":     {Title: "T", Org: "O", Start: "2020-01", End: "soon"},
		"ends early":  {Title: "T", Org: "O", Start: "2020-05", End: "2020-01"},
		"no dates":    {Title: "T", Org: "O"},
		"group name":  {Title: "T", Org: "O", Start: "2020-01", Groups: []PointGroup{{Points: []string{"p"}}}},
		"empty group": {Title: "T", Org: "O", Start: "2020-01", Groups: []PointGroup{{Name: "G"}}},
	}
	for name, e := range bad {
		if err := (CV{Education: []Entry{e}}).validate(); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if got := monthText("2022-05"); got != "May 2022" {
		t.Errorf("monthText = %q", got)
	}
}

func TestReadJSONRejectsUnknownKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "site.json")
	if err := os.WriteFile(p, []byte(`{"title":"x","titel":"y"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var s Site
	if err := readJSON(p, &s); err == nil {
		t.Fatal("want an error for an unknown key")
	}
}

func TestProjectValidate(t *testing.T) {
	for _, ok := range []Project{
		{Name: "N", Year: "2025", Summary: "S", Link: "https://example.com/", LinkText: "L"},
		{Name: "N", Year: "2024", Summary: "S"},
		{Name: "N", Year: "2018–2021", Summary: "S"},
		{Name: "N", Year: "2021–present", Summary: "S"},
		{Name: "N", Summary: "S"},
	} {
		if err := ok.validate("x.json"); err != nil {
			t.Error(err)
		}
	}
	bad := map[string]Project{
		"no name":      {Year: "2025", Summary: "S"},
		"no summary":   {Name: "N", Year: "2025"},
		"bad year":     {Name: "N", Year: "25", Summary: "S"},
		"hyphen range": {Name: "N", Year: "2018-2021", Summary: "S"},
		"link alone":   {Name: "N", Year: "2025", Summary: "S", Link: "https://example.com/"},
		"text alone":   {Name: "N", Year: "2025", Summary: "S", LinkText: "L"},
		"http link":    {Name: "N", Year: "2025", Summary: "S", Link: "http://example.com/", LinkText: "L"},
		"script link":  {Name: "N", Year: "2025", Summary: "S", Link: "javascript:alert(1)", LinkText: "L"},
		"relative":     {Name: "N", Year: "2025", Summary: "S", Link: "/x", LinkText: "L"},
	}
	for name, p := range bad {
		if err := p.validate("x.json"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestReadPortfolioOrder(t *testing.T) {
	dir := t.TempDir()
	for f, body := range map[string]string{
		"02_b.json": `{"name":"Old","year":"2020","summary":"S"}`,
		"01_z.json": `{"name":"Zed","year":"2025","summary":"S"}`,
		"03_a.json": `{"name":"Abe","year":"2025","summary":"S"}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := readPortfolio(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range got {
		names = append(names, p.Name)
	}
	if strings.Join(names, ",") != "Zed,Old,Abe" {
		t.Errorf("order = %v", names)
	}
	if none, err := readPortfolio(filepath.Join(dir, "missing")); err != nil || len(none) != 0 {
		t.Errorf("missing folder: %v, %v", none, err)
	}
}
