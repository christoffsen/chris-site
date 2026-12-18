// Package build turns content/, templates/ and static/ into the site in dist/.
package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Christoffsen/chris-site/internal/check"
)

// cssOrder is the cascade layer order. Each name is one file in static/css
// and one @layer inside it.
var cssOrder = []string{"reset", "tokens", "schemes", "layout", "components"}

// Run builds the site from root into out, then checks every page.
func Run(root, out string) error {
	if !filepath.IsAbs(out) {
		out = filepath.Join(root, out)
	}
	if err := safeOut(root, out); err != nil {
		return err
	}

	var site Site
	if err := readJSON(filepath.Join(root, "content", "site.json"), &site); err != nil {
		return err
	}
	if err := site.validate(); err != nil {
		return err
	}
	var cv CV
	if err := readJSON(filepath.Join(root, "content", "cv.json"), &cv); err != nil {
		return err
	}
	if err := cv.validate(); err != nil {
		return err
	}
	projects, err := readPortfolio(filepath.Join(root, "content", "portfolio"))
	if err != nil {
		return err
	}

	schemes, err := os.ReadFile(filepath.Join(root, "static", "css", "schemes.css"))
	if err != nil {
		return err
	}
	if errs := check.Palette(string(schemes)); len(errs) > 0 {
		return errors.Join(errs...)
	}

	if err := os.RemoveAll(out); err != nil {
		return err
	}
	assets, err := writeStatic(filepath.Join(root, "static"), out)
	if err != nil {
		return err
	}

	tmpl, err := template.New("").Funcs(template.FuncMap{
		"asset": func(name string) (string, error) {
			p, ok := assets[name]
			if !ok {
				return "", fmt.Errorf("unknown asset %q", name)
			}
			return p, nil
		},
		"month": monthText,
	}).ParseGlob(filepath.Join(root, "templates", "*.html"))
	if err != nil {
		return err
	}

	// index.html is the home page. 404.html is what nginx serves, with a
	// 404 status, for any address the site doesn't have; it shares the
	// home page's head, header and footer, and stays out of the sitemap.
	for _, pg := range []struct {
		file     string
		notFound bool
	}{{"index.html", false}, {"404.html", true}} {
		var page bytes.Buffer
		data := struct {
			Site     Site
			CV       CV
			Projects []Project
			NotFound bool
		}{site, cv, projects, pg.notFound}
		if err := tmpl.ExecuteTemplate(&page, "base.html", data); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, pg.file), page.Bytes(), 0o644); err != nil {
			return err
		}
	}

	if err := os.WriteFile(filepath.Join(out, "sitemap.xml"), sitemap(site.URL, []string{"/"}), 0o644); err != nil {
		return err
	}

	if errs := check.Dist(out); len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// safeOut refuses to clear the repository root or anything above it.
func safeOut(root, out string) error {
	r, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	o, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if o == r || strings.HasPrefix(r, o+string(filepath.Separator)) || o == string(filepath.Separator) {
		return fmt.Errorf("refusing to use %s as the output directory", out)
	}
	return nil
}

var fontURL = regexp.MustCompile(`url\("\.\./fonts/([a-z0-9_]+\.woff2)"\)`)

// writeStatic copies static/ into out, giving fonts, images, scripts and
// the joined stylesheet content-hashed names for long caching. It returns a
// map from logical name ("css/main.css") to the served path.
func writeStatic(src, out string) (map[string]string, error) {
	assets := map[string]string{}

	// Fonts and images: hashed. License texts: copied as they are.
	for _, dir := range []string{"fonts", "img", "js"} {
		entries, err := os.ReadDir(filepath.Join(src, dir))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(src, dir, e.Name()))
			if err != nil {
				return nil, err
			}
			name := e.Name()
			if strings.HasSuffix(name, ".txt") {
				if err := put(out, path.Join(dir, name), b); err != nil {
					return nil, err
				}
				continue
			}
			served := hashed(path.Join(dir, name), b)
			if err := put(out, served, b); err != nil {
				return nil, err
			}
			assets[path.Join(dir, name)] = "/" + served
		}
	}

	// Stylesheet: the five layer files joined in order, font URLs rewritten.
	var css bytes.Buffer
	css.WriteString("@layer " + strings.Join(cssOrder, ", ") + ";\n")
	for _, name := range cssOrder {
		b, err := os.ReadFile(filepath.Join(src, "css", name+".css"))
		if err != nil {
			return nil, err
		}
		css.WriteString("\n/* " + name + ".css */\n")
		css.Write(b)
	}
	var missing []string
	joined := fontURL.ReplaceAllStringFunc(css.String(), func(m string) string {
		file := fontURL.FindStringSubmatch(m)[1]
		p, ok := assets["fonts/"+file]
		if !ok {
			missing = append(missing, file)
			return m
		}
		return `url("` + p + `")`
	})
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("stylesheet names fonts that aren't in static/fonts: %s", strings.Join(missing, ", "))
	}
	served := hashed("css/main.css", []byte(joined))
	if err := put(out, served, []byte(joined)); err != nil {
		return nil, err
	}
	assets["css/main.css"] = "/" + served
	return assets, nil
}

// hashed turns "css/main.css" into "css/main.3f2a1c9e.css".
func hashed(name string, b []byte) string {
	sum := sha256.Sum256(b)
	ext := path.Ext(name)
	return strings.TrimSuffix(name, ext) + "." + hex.EncodeToString(sum[:4]) + ext
}

func put(out, rel string, b []byte) error {
	p := filepath.Join(out, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

// sitemap lists each page's address for search engines. It carries no
// dates, so the same content always builds the same file.
func sitemap(base string, pages []string) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range pages {
		b.WriteString("<url><loc>")
		xml.EscapeText(&b, []byte(base+p))
		b.WriteString("</loc></url>\n")
	}
	b.WriteString("</urlset>\n")
	return b.Bytes()
}
