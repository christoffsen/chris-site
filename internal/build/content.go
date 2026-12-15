package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// Site holds the settings in content/site.json.
type Site struct {
	URL         string   `json:"url"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Copyright   string   `json:"copyright"`
	About       []string `json:"about"`
	Sample      bool     `json:"sample"`
}

// validate checks the settings the build relies on. URL is the site's
// address with no trailing slash, used for sitemap.xml.
func (s Site) validate() error {
	u, err := url.Parse(s.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return fmt.Errorf("site.json: url must be https://host with nothing after the host, got %q", s.URL)
	}
	return nil
}

// CV holds content/cv.json.
type CV struct {
	Sample     bool         `json:"sample"`
	Experience []Entry      `json:"experience"`
	Education  []Entry      `json:"education"`
	Skills     []SkillGroup `json:"skills"`
}

// Entry is one job or one course of study. Start and End are "YYYY-MM";
// an empty End means the entry is current, and an empty Start shows only
// the month it ended.
type Entry struct {
	Title    string       `json:"title"`
	Org      string       `json:"org"`
	Location string       `json:"location"`
	Start    string       `json:"start"`
	End      string       `json:"end"`
	Points   []string     `json:"points"`
	Groups   []PointGroup `json:"groups"`
}

// PointGroup is a run of points under a short heading, as a CV splits a
// role into areas such as Leadership.
type PointGroup struct {
	Name   string   `json:"name"`
	Points []string `json:"points"`
}

// Project is one piece of selected work, read from its own file in
// content/portfolio/. Year is optional: "YYYY", "YYYY–YYYY" or
// "YYYY–present", with an en dash. Link and LinkText are optional, but
// come together; Link must be https. Sample marks placeholder entries.
type Project struct {
	Sample   bool     `json:"sample"`
	Name     string   `json:"name"`
	Year     string   `json:"year"`
	Summary  string   `json:"summary"`
	Tools    []string `json:"tools"`
	Link     string   `json:"link"`
	LinkText string   `json:"link_text"`
}

var yearRe = regexp.MustCompile(`^[0-9]{4}(–([0-9]{4}|present))?$`)

func (it Project) validate(file string) error {
	if it.Name == "" || it.Summary == "" {
		return fmt.Errorf("%s: a project needs a name and a summary", file)
	}
	if it.Year != "" && !yearRe.MatchString(it.Year) {
		return fmt.Errorf("%s: year must be YYYY, YYYY–YYYY or YYYY–present, got %q", file, it.Year)
	}
	if (it.Link == "") != (it.LinkText == "") {
		return fmt.Errorf("%s: link and link_text come together", file)
	}
	if it.Link != "" {
		u, err := url.Parse(it.Link)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
			return fmt.Errorf("%s: link must be an https address, got %q", file, it.Link)
		}
	}
	return nil
}

// readPortfolio reads every .json file in dir in file name order, so a
// number at the front of a name (01_..., 02_...) sets where it shows. A
// missing folder means no projects.
func readPortfolio(dir string) ([]Project, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var out []Project
	for _, n := range names {
		var p Project
		if err := readJSON(n, &p); err != nil {
			return nil, err
		}
		if err := p.validate(filepath.Base(n)); err != nil {
			return nil, fmt.Errorf("portfolio/%w", err)
		}
		out = append(out, p)
	}
	return out, nil
}

// SkillGroup is a named list of skills.
type SkillGroup struct {
	Name  string   `json:"name"`
	Items []string `json:"items"`
}

// readJSON decodes a file strictly, so a misspelled key fails the build
// instead of silently dropping content.
func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func (c CV) validate() error {
	for _, list := range [][]Entry{c.Experience, c.Education} {
		for _, e := range list {
			if e.Title == "" || e.Org == "" {
				return fmt.Errorf("cv.json: an entry is missing its title or org")
			}
			for _, g := range e.Groups {
				if g.Name == "" || len(g.Points) == 0 {
					return fmt.Errorf("cv.json: %s: a group is missing its name or points", e.Title)
				}
			}
			// An entry may give only the month it ended, as a CV often does
			// for a degree, but it needs at least one date.
			if e.Start == "" && e.End == "" {
				return fmt.Errorf("cv.json: %s: needs a start or an end", e.Title)
			}
			var start time.Time
			if e.Start != "" {
				var err error
				if start, err = parseMonth(e.Start); err != nil {
					return fmt.Errorf("cv.json: %s: start: %w", e.Title, err)
				}
			}
			if e.End != "" {
				end, err := parseMonth(e.End)
				if err != nil {
					return fmt.Errorf("cv.json: %s: end: %w", e.Title, err)
				}
				if e.Start != "" && end.Before(start) {
					return fmt.Errorf("cv.json: %s: ends before it starts", e.Title)
				}
			}
		}
	}
	return nil
}

func parseMonth(s string) (time.Time, error) {
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return t, fmt.Errorf("want YYYY-MM, got %q", s)
	}
	return t, nil
}

// monthText turns "2022-05" into "May 2022".
func monthText(s string) string {
	t, err := parseMonth(s)
	if err != nil {
		return s
	}
	return t.Format("January 2006")
}
