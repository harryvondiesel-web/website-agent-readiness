package main

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDescriptionSourcesAndFileMeasurements(t *testing.T) {
	const description = "Café & pottery 🏺"
	const existing = "# Existing guide\nAn older summary, not the current page description. Café 🏺\n"
	const content = `<title>Fern Studio</title>
<meta property="og:description" content="Social card description">
<meta name="twitter:description" content="Twitter card description">
<meta name="description" content="Café &amp; pottery 🏺">
<h1>Our studio</h1>
<script type="application/ld+json">{"@type":"Organization","description":"Structured data description"}</script>`
	r, paths := offline(t, replies{
		"/shop":     response(200, "text/html", content),
		"/llms.txt": response(200, "text/plain", existing),
	})
	p, f := find(t, r, "page"), find(t, r, "llms")
	if p.Evidence != "Fetched page meta description · “"+description+"”" ||
		p.Source != "https://shop.example/shop" {
		t.Fatal(p)
	}
	if f.Evidence != fmt.Sprintf("Existing website file · %d UTF-8 bytes. Contents and accuracy require owner review.", len(existing)) ||
		f.Source != "https://shop.example/llms.txt" {
		t.Fatal(f)
	}
	c := r.Comparison
	draft := r.Files["llms.txt"]
	if c == nil || c.ExistingBytes != len(existing) || c.DraftBytes != len(draft) ||
		c.ExistingLines != 2 || c.Identical || len(paths) != 4 ||
		c.ExistingBytes == c.DraftBytes || c.ExistingBytes == utf8.RuneCountInString(existing) ||
		c.DraftBytes == utf8.RuneCountInString(draft) {
		t.Fatal(c, paths)
	}
	for name, file := range r.Files {
		if !strings.Contains(file, "Source page meta description: “"+description+"”") {
			t.Error(name, file)
		}
		for _, other := range []string{"Social card description", "Twitter card description", "Structured data description", "An older summary"} {
			if strings.Contains(file, other) {
				t.Error("misattributed description", name, other)
			}
		}
	}
}
