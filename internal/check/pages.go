package check

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Dist checks every HTML file under dir.
func Dist(dir string) []error {
	var errs []error
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".html") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		for _, e := range Page(string(b), func(target string) bool {
			_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(target)))
			return err == nil
		}) {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.ToSlash(rel), e))
		}
		return nil
	})
	if err != nil {
		errs = append(errs, err)
	}
	return errs
}

var (
	styleTag   = regexp.MustCompile(`(?i)<style[\s>]`)
	inlineAttr = regexp.MustCompile(`(?i)^(style|on[a-z]+)$`)
	controls   = map[string]bool{"input": true, "select": true, "textarea": true}
	srcAttrs   = map[string]string{"a": "href", "link": "href", "script": "src", "img": "src", "source": "src"}
)

// Page checks one page. exists reports whether a site path such as
// "css/main.3f2a1c9e.css" is in the output.
func Page(html string, exists func(string) bool) []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if styleTag.MatchString(html) {
		add("has a <style> element")
	}

	d := xml.NewDecoder(strings.NewReader(html))
	d.Strict = false
	d.AutoClose = xml.HTMLAutoClose
	d.Entity = xml.HTMLEntity

	ids := map[string]int{}
	labelFor := map[string]bool{}
	type control struct{ tag, id string }
	var unlabeled []control
	var fragments []string
	var stack []string
	labelDepth := 0
	lastHeading, h1s := 0, 0
	sawHTML := false

	// Links and buttons need a name: visible text or aria-label.
	type named struct {
		tag   string
		depth int
		name  bool
	}
	var open []*named

	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			add("can't be read: %v", err)
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			tag := strings.ToLower(t.Name.Local)
			attr := map[string]string{}
			for _, a := range t.Attr {
				name := strings.ToLower(a.Name.Local)
				if a.Name.Space != "" {
					name = strings.ToLower(a.Name.Space) + ":" + name
				}
				attr[name] = a.Value
				if inlineAttr.MatchString(name) {
					add("<%s> has an inline %s attribute", tag, name)
				}
			}
			if id, ok := attr["id"]; ok {
				ids[id]++
			}
			switch {
			case tag == "html":
				sawHTML = true
				if attr["lang"] == "" {
					add("<html> has no lang")
				}
			case tag == "script":
				if attr["src"] == "" {
					add("has a <script> without src")
				}
			case tag == "img":
				if _, ok := attr["alt"]; !ok {
					add("<img src=%q> has no alt", attr["src"])
				}
			case tag == "label":
				labelDepth++
				if f := attr["for"]; f != "" {
					labelFor[f] = true
				}
			case len(tag) == 2 && tag[0] == 'h' && tag[1] >= '1' && tag[1] <= '6':
				lvl := int(tag[1] - '0')
				if lvl == 1 {
					h1s++
				}
				if lastHeading == 0 && lvl != 1 {
					add("first heading is <%s>, not <h1>", tag)
				} else if lastHeading > 0 && lvl > lastHeading+1 {
					add("heading jumps from <h%d> to <%s>", lastHeading, tag)
				}
				lastHeading = lvl
			}
			if controls[tag] && attr["type"] != "hidden" {
				if labelDepth == 0 && attr["aria-label"] == "" && attr["aria-labelledby"] == "" {
					unlabeled = append(unlabeled, control{tag, attr["id"]})
				}
			}
			if tag == "a" || tag == "button" {
				n := &named{tag: tag, depth: len(stack) + 1, name: attr["aria-label"] != "" || attr["aria-labelledby"] != ""}
				open = append(open, n)
				if tag == "a" && attr["href"] == "" {
					add("<a> has no href")
				}
			}
			if key, ok := srcAttrs[tag]; ok {
				if v := attr[key]; v != "" {
					if frag, err := checkLink(v, exists); err != nil {
						add("<%s %s=%q>: %v", tag, key, v, err)
					} else if frag != "" {
						fragments = append(fragments, frag)
					}
				}
			}
			stack = append(stack, tag)
		case xml.EndElement:
			tag := strings.ToLower(t.Name.Local)
			if tag == "label" && labelDepth > 0 {
				labelDepth--
			}
			if len(open) > 0 && open[len(open)-1].depth == len(stack) && open[len(open)-1].tag == tag {
				n := open[len(open)-1]
				open = open[:len(open)-1]
				if !n.name {
					add("a <%s> has no text or aria-label", tag)
				}
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				for _, n := range open {
					n.name = true
				}
			}
		}
	}

	if !sawHTML {
		add("has no <html> element")
	}
	if h1s != 1 {
		add("has %d <h1> elements, want 1", h1s)
	}
	for id, n := range ids {
		if n > 1 {
			add("id %q is used %d times", id, n)
		}
	}
	for _, c := range unlabeled {
		if c.id == "" || !labelFor[c.id] {
			add("<%s id=%q> has no label", c.tag, c.id)
		}
	}
	for _, f := range fragments {
		if ids[f] == 0 {
			add("link to #%s, but no element has that id", f)
		}
	}
	return errs
}

// checkLink checks a same-site reference. It returns the fragment of a
// same-page link ("#cv" gives "cv") so the caller can check the id exists.
// Links to other sites are allowed and not fetched.
func checkLink(v string, exists func(string) bool) (string, error) {
	if strings.HasPrefix(v, "#") {
		return v[1:], nil
	}
	u, err := url.Parse(v)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "https", "mailto":
		return "", nil
	case "":
	default:
		return "", fmt.Errorf("scheme %q isn't allowed", u.Scheme)
	}
	if u.Host != "" {
		return "", fmt.Errorf("protocol-relative links aren't allowed")
	}
	if !strings.HasPrefix(u.Path, "/") {
		return "", fmt.Errorf("same-site links must start with /")
	}
	p := strings.TrimPrefix(path.Clean(u.Path), "/")
	if p == "" || strings.HasSuffix(u.Path, "/") {
		p = path.Join(p, "index.html")
	}
	if !exists(p) {
		return "", fmt.Errorf("nothing is built at %s", u.Path)
	}
	return "", nil
}
