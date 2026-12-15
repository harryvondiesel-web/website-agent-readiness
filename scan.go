package main

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	present     = "Found"
	missing     = "Missing"
	unreachable = "Unreachable"
	skipped     = "Not assessed"
	review      = "Review"
)

type finding struct {
	Kind     string   `json:"kind"`
	Name     string   `json:"name"`
	State    string   `json:"state"`
	Source   string   `json:"source"`
	Evidence string   `json:"evidence"`
	Advice   string   `json:"advice,omitempty"`
	Details  []string `json:"details,omitempty"`
	Path     []hop    `json:"path"`
}

type report struct {
	URL        string            `json:"url"`
	Demo       bool              `json:"demo"`
	Findings   []finding         `json:"findings"`
	Files      map[string]string `json:"files"`
	Requests   int               `json:"requests"`
	Bytes      int               `json:"bytes"`
	Comparison *fileComparison   `json:"comparison,omitempty"`
}

// Only aggregate measurements leave the scanner. The existing text is
// already in the bounded response, and never enters a draft or a log.
type fileComparison struct {
	ExistingBytes int  `json:"existingBytes"`
	DraftBytes    int  `json:"draftBytes"`
	ExistingLines int  `json:"existingLines"`
	DraftLines    int  `json:"draftLines"`
	Identical     bool `json:"identical"`
}

func compareText(existing []byte, draft string) *fileComparison {
	count := func(body []byte) int {
		n := 0
		for line := range bytes.Lines(body) {
			if len(bytes.TrimSpace(line)) > 0 {
				n++
			}
		}
		return n
	}
	b := []byte(draft)
	return &fileComparison{
		ExistingBytes: len(existing), DraftBytes: len(b),
		ExistingLines: count(existing), DraftLines: count(b),
		Identical: bytes.Equal(existing, b),
	}
}

func quantity(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

func (r resource) finding(kind, name string) finding {
	f := finding{Kind: kind, Name: name, Source: r.URL.String(), State: r.state, Evidence: r.reason, Path: r.path}
	if f.State == "" {
		f.State = present
	}
	return f
}

func inspectRules(r resource, u *url.URL) (finding, *robots) {
	f := r.finding("robots", "Crawler access")
	if r.state != "" {
		f.Evidence += " Agent rules could not be assessed."
		return f, nil
	}
	if looksHTML(r) {
		f.State = review
		f.Evidence = "The robots URL returned HTML. Agent rules not assessed."
		return f, nil
	}
	p, err := parseRobots(r.body)
	if err != nil {
		f.State = review
		f.Evidence = err.Error() + " Agent rules not assessed."
		return f, nil
	}
	f.Evidence = fmt.Sprintf("%s and %s. Rules for %s", quantity(len(p.groups), "user-agent group"), quantity(p.mapCount, "sitemap declaration"), short(u.RequestURI(), 140))
	var denied []string
	for _, a := range []string{"*", product, "GPTBot", "OAI-SearchBot", "ClaudeBot", "Googlebot"} {
		ok, msg := p.decision(a, u)
		if !ok {
			f.State = review
			denied = append(denied, a)
		}
		f.Details = append(f.Details, a+" · "+msg)
	}
	if len(denied) > 0 {
		f.Evidence += " disallow access for " + strings.Join(denied, ", ") + "."
		f.Details = append(f.Details, "Confirm that any restrictions are intentional before changing them.")
	} else {
		f.Evidence += " allow the sampled agents."
	}
	if p.ignored != 0 {
		f.State = review
		f.Details = append(f.Details, fmt.Sprintf("Ignored %d incomplete or misplaced lines.", p.ignored))
	}
	if p.mapCount > len(p.maps) {
		f.Details = append(f.Details, "Only the first eight sitemap declarations were considered.")
	}
	return f, &p
}

func inspectPage(r resource) (finding, finding, *page) {
	f := r.finding("page", "What the page says")
	j := r.finding("json", "JSON-LD in the page code")
	if r.state != "" {
		j.State = skipped
		j.Evidence = "No usable page to inspect for JSON-LD."
		return f, j, nil
	}
	p, err := parsePage(r)
	if err != nil {
		f.State = review
		f.Evidence = err.Error()
		j.State = skipped
		j.Evidence = "JSON-LD requires a readable HTML page."
		return f, j, nil
	}
	if p.scriptShell {
		f.State = skipped
		f.Evidence = "The HTML contains scripts but no readable body text. This checker does not run JavaScript. Compare the page source with the rendered page in your browser."
		j.State = skipped
		j.Evidence = "The page may load content through JavaScript. Rendered markup was not assessed."
		return f, j, nil
	}
	if p.title != "" {
		f.Details = append(f.Details, "Title · "+p.title)
	} else {
		f.State = review
		f.Details = append(f.Details, "No page title found.")
	}
	if p.heading != "" {
		f.Details = append(f.Details, "First heading · "+p.heading)
	}
	if p.description != "" {
		f.Evidence = "Fetched page meta description · “" + p.description + "”"
	} else {
		f.State = review
		f.Evidence = "No meta description found in the fetched HTML."
		f.Advice = "Open this page in your website editor (CMS). In SEO settings, add a short meta description using only facts you can verify on this page. If the field is missing, ask your developer to add it."
	}
	f.Details = append(f.Details, quantity(len(p.links), "same-origin link")+" selected for the drafts. Same-origin means the same website address, including the protocol, host and port.")
	j.Evidence = fmt.Sprintf("%s, %d malformed.", quantity(p.blocks, "JSON-LD block"), len(p.bad))
	if p.blocks == 0 {
		j.State = missing
		j.Evidence = "No JSON-LD found in the fetched HTML."
		j.Advice = "Check the schema settings in your CMS or SEO plugin, or ask your developer to check the page template. If you add JSON-LD, use only verified business facts shown on this page."
	} else {
		if len(p.bad) != 0 || p.truncated != 0 || len(p.types) == 0 {
			j.State = review
		}
		if len(p.types) > 0 {
			j.Evidence += " Types include " + strings.Join(p.types, ", ") + "."
		} else {
			j.Evidence += " No readable @type values."
		}
		if p.truncated != 0 {
			j.Details = append(j.Details, "Inspection incomplete. Block or nesting limit reached.")
		}
		if len(p.bad) != 0 {
			j.Details = append(j.Details, p.bad[:min(len(p.bad), 8)]...)
			j.Details = append(j.Details, "Check the JSON syntax of each block. Use a JSON object or array and verify it against the visible page.")
		}
		for _, offer := range p.offerings {
			j.Details = append(j.Details, "Named in JSON-LD · "+offer)
		}
	}
	return f, j, &p
}

func inspectLLMs(r resource) finding {
	f := r.finding("llms", "llms.txt")
	if r.state == "" {
		switch {
		case looksHTML(r):
			f.State = review
			f.Evidence = "HTML returned at the text file URL. Check for a fallback page."
		case !utf8.Valid(r.body) || strings.ContainsRune(string(r.body), 0):
			f.State = review
			f.Evidence = "Expected readable UTF-8 text."
		case strings.TrimSpace(string(r.body)) == "":
			f.State = review
			f.Evidence = "The file is empty."
		default:
			f.Evidence = fmt.Sprintf("Existing website file · %d UTF-8 bytes. Contents and accuracy require owner review.", len(r.body))
		}
	}
	if f.State == missing {
		f.Evidence += " This optional file can be absent even when agents can read your site."
	} else {
		f.Details = []string{"This file is optional. Its absence does not mean a site is invisible to agents."}
	}
	return f
}

func inspectMap(r resource, name string) finding {
	f := r.finding("map", name)
	if r.state == "" {
		summary, err := parseMap(r.body, r.URL)
		if err != nil {
			f.State = review
			f.Evidence = err.Error()
		} else {
			f.Evidence = summary
		}
	}
	return f
}

func scan(ctx context.Context, u *url.URL, get exchange, demo bool) report {
	s := session{origin: u, get: get, timeout: requestLimit}
	root := func(path string) *url.URL { return &url.URL{Scheme: u.Scheme, Host: u.Host, Path: path} }
	r := report{URL: u.String(), Demo: demo}
	rr := s.fetch(ctx, root("/robots.txt"))
	rf, policy := inspectRules(rr, u)
	if policy != nil {
		s.permitted = func(target *url.URL) bool { ok, _ := policy.decision(product, target); return ok }
	}
	pageResource := s.fetch(ctx, u)
	pf, jf, p := inspectPage(pageResource)
	guide := s.fetch(ctx, root("/llms.txt"))
	lf := inspectLLMs(guide)
	conventional := root("/sitemap.xml")
	name := "Sitemap · conventional"
	seen := map[string]bool{conventional.String(): true}
	var declared []*url.URL
	if policy != nil {
		for i, raw := range policy.maps {
			dest, err := validate(raw, nil)
			if err != nil {
				rf.State = review
				rf.Details = append(rf.Details, fmt.Sprintf("Sitemap declaration %d · invalid or unsafe URL omitted.", i+1))
				continue
			}
			rf.Details = append(rf.Details, "Sitemap · "+dest.String())
			if dest.String() == conventional.String() {
				name = "Sitemap · declared & conventional"
			}
			if !seen[dest.String()] {
				declared = append(declared, dest)
				seen[dest.String()] = true
			}
		}
	}
	r.Findings = []finding{pf, rf, inspectMap(s.fetch(ctx, conventional), name)}
	for _, dest := range declared {
		r.Findings = append(r.Findings, inspectMap(s.fetch(ctx, dest), "Sitemap · declared"))
	}
	r.Findings = append(r.Findings, jf, lf)
	r.Files = drafts(p, pageResource.URL, demo)
	if lf.State == present {
		r.Comparison = compareText(guide.body, r.Files["llms.txt"])
	}
	r.Requests = s.requests
	r.Bytes = s.bytes
	return r
}
