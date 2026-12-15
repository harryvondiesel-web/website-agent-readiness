package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
)

func short(s string, n int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	for i := range s {
		if n == 0 {
			return s[:i] + "…"
		}
		n--
	}
	return s
}

func media(s string) string { m, _, _ := mime.ParseMediaType(s); return m }
func looksHTML(r resource) bool {
	m := media(r.mime)
	pre := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(string(r.body[:min(len(r.body), 1024)]), "\ufeff")))
	return m == "text/html" || m == "application/xhtml+xml" || strings.HasPrefix(pre, "<!doctype html") || strings.HasPrefix(pre, "<html") || strings.HasPrefix(pre, "<head") || strings.HasPrefix(pre, "<body")
}

type link struct{ label, href string }
type page struct {
	title, description, heading string
	links                       []link
	types, offerings            []string
	blocks, truncated           int
	bad                         []string
	scriptShell                 bool
}

func uniqueAdd(list *[]string, s string) {
	if s != "" && len(*list) < 32 && !slices.Contains(*list, s) {
		*list = append(*list, s)
	}
}

// Only named Product and Service entries are quoted as possible offerings.
// No context resolution, script evaluation, following IDs or inference.
func (p *page) jsonLD(raw []byte) {
	p.blocks++
	if p.blocks > 100 {
		p.truncated++
		return
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if !json.Valid(raw) || dec.Decode(&v) != nil {
		p.bad = append(p.bad, fmt.Sprintf("Block %d contains invalid JSON.", p.blocks))
		return
	}
	switch v.(type) {
	case []any, map[string]any:
	default:
		p.bad = append(p.bad, fmt.Sprintf("Block %d does not contain an object or array.", p.blocks))
		return
	}
	var visit func(any, int)
	visit = func(v any, d int) {
		if d > 48 {
			p.truncated++
			return
		}
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				visit(item, d+1)
			}
		case map[string]any:
			var types []any
			if arr, ok := x["@type"].([]any); ok {
				types = arr
			} else {
				types = []any{x["@type"]}
			}
			for _, item := range types {
				t, ok := item.(string)
				if !ok {
					continue
				}
				t = short(t, 80)
				uniqueAdd(&p.types, t)
				local := strings.TrimPrefix(strings.TrimPrefix(t, "https://schema.org/"), "http://schema.org/")
				if local == "Product" || local == "Service" {
					if name, ok := x["name"].(string); ok && short(name, 120) != "" {
						uniqueAdd(&p.offerings, local+" · "+short(name, 120))
					}
				}
			}
			// Traversal order must not depend on Go map iteration.
			var keys []string
			for k := range x {
				if k != "@context" {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			for _, k := range keys {
				visit(x[k], d+1)
			}
		}
	}
	visit(v, 0)
}

func attr(t html.Token, key string) string {
	for _, a := range t.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func parsePage(r resource) (page, error) {
	var p page
	if !looksHTML(r) || !utf8.Valid(r.body) {
		return p, errors.New("Expected a UTF-8 HTML document.")
	}
	z := html.NewTokenizer(bytes.NewReader(r.body))
	var anchors []link
	var anchor *link
	var base string
	var inTitle, inH1, inLD, haveBase, gotHTML, ignoreText bool
	var hasScript, hasText bool
	var script []byte
	templates := 0
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			if z.Err() != io.EOF {
				return page{}, errors.New("Could not read the HTML.")
			}
			if inLD {
				p.blocks++
				p.bad = append(p.bad, fmt.Sprintf("Block %d has no closing script tag.", p.blocks))
			}
			break
		}
		if kind == html.TextToken {
			if templates > 0 {
				continue
			}
			if inLD {
				script = append(script, z.Text()...)
				continue
			}
			if ignoreText {
				continue
			}
			if !hasText || inTitle || inH1 || anchor != nil {
				raw := z.Text()
				if !inTitle && len(bytes.TrimSpace(raw)) > 0 {
					hasText = true
				}
				text := string(raw)
				if inTitle && len(p.title) < 1024 {
					p.title += text
				}
				if inH1 && len(p.heading) < 1024 {
					p.heading += text
				}
				if anchor != nil && len(anchor.label) < 512 {
					anchor.label += text
				}
			}
			continue
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken && kind != html.EndTagToken {
			continue
		}
		t := z.Token()
		if kind == html.EndTagToken {
			if t.Data == "template" && templates > 0 {
				templates--
				continue
			}
			if templates > 0 {
				continue
			}
			switch t.Data {
			case "title":
				inTitle = false
			case "h1":
				inH1 = false
			case "a":
				anchor = nil
			case "style", "noscript", "iframe":
				ignoreText = false
			case "script":
				ignoreText = false
				if inLD {
					p.jsonLD(script)
					script = nil
					inLD = false
				}
			}
			continue
		}
		if t.Data == "template" {
			templates++
		}
		if templates > 0 {
			continue
		}
		gotHTML = true
		switch t.Data {
		case "base":
			if !haveBase {
				base = attr(t, "href")
				haveBase = true
			}
		case "title":
			inTitle = p.title == ""
		case "h1":
			inH1 = p.heading == ""
		case "meta":
			if p.description == "" && strings.EqualFold(attr(t, "name"), "description") {
				p.description = attr(t, "content")
			}
		case "a":
			anchor = nil
			href := attr(t, "href")
			if href != "" && !strings.HasPrefix(href, "#") && len(anchors) < 256 {
				anchors = append(anchors, link{href: href})
				anchor = &anchors[len(anchors)-1]
			}
		case "style", "noscript", "iframe":
			ignoreText = true
		case "script":
			hasScript = true
			ignoreText = true
			inLD = media(attr(t, "type")) == "application/ld+json"
		}
	}
	if !gotHTML {
		return page{}, errors.New("No HTML elements found in the response.")
	}
	// A title alone can be a loading placeholder. Keep any actual JSON-LD
	// evidence, including syntax errors, even on a text-free page.
	p.scriptShell = hasScript && !hasText && p.blocks == 0
	p.title = short(p.title, 160)
	p.description = short(p.description, 320)
	p.heading = short(p.heading, 160)
	slices.Sort(p.types)
	baseURL := r.URL
	if base != "" {
		var err error
		baseURL, err = reference(r.URL, base, r.URL)
		if err != nil {
			return p, nil
		}
	}
	p.links = selectLinks(anchors, baseURL, r.URL)
	return p, nil
}

// Strict, streaming structural check. No DTDs, custom entities, XInclude,
// stylesheet loading, nested sitemap requests or loc requests.
func parseMap(body []byte, origin *url.URL) (string, error) {
	d := xml.NewDecoder(bytes.NewReader(body))
	var root, entry string
	var loc strings.Builder
	depth, count, valid, external := 0, 0, 0, 0
	inEntry, inLoc, hasLoc := false, false, false
	invalid := errors.New("Malformed XML or unexpected sitemap structure.")
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", invalid
		}
		switch t := tok.(type) {
		case xml.Directive:
			return "", errors.New("XML directives and DTDs are refused.")
		case xml.StartElement:
			depth++
			if depth > 64 || inLoc {
				return "", invalid
			}
			switch depth {
			case 1:
				if root != "" {
					return "", invalid
				}
				root = t.Name.Local
				switch root {
				case "urlset":
					entry = "url"
				case "sitemapindex":
					entry = "sitemap"
				default:
					return "", invalid
				}
			case 2:
				if t.Name.Local != entry {
					return "", invalid
				}
				count++
				inEntry = true
				hasLoc = false
			case 3:
				if inEntry && t.Name.Local == "loc" {
					if hasLoc {
						return "", invalid
					}
					loc.Reset()
					inLoc = true
					hasLoc = true
				}
			}
		case xml.CharData:
			if inLoc {
				if loc.Len()+len(t) > 4096 {
					return "", invalid
				}
				loc.Write(t)
			} else if depth <= 2 && len(bytes.TrimSpace(t)) > 0 {
				return "", invalid
			}
		case xml.EndElement:
			if inLoc {
				u, e := validate(strings.TrimSpace(loc.String()), nil)
				if e == nil {
					valid++
					if u.Scheme != origin.Scheme || u.Host != origin.Host {
						external++
					}
				}
				inLoc = false
			}
			if depth == 2 {
				inEntry = false
			}
			depth--
		}
	}
	if root == "" || depth != 0 {
		return "", invalid
	}
	label := "Page list (urlset)"
	if root == "sitemapindex" {
		label = "List of sitemaps (sitemapindex)"
	}
	summary := fmt.Sprintf("%s · %d of %d addresses have a usable format. No links followed.", label, valid, count)
	if external > 0 {
		summary += fmt.Sprintf(" %d off-origin (different protocol, host or port).", external)
	}
	if valid != count || count == 0 {
		return "", errors.New(summary + " Check empty or invalid entries.")
	}
	return summary, nil
}
