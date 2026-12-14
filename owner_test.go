package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestComparisonUsesAlreadyReadGuide(t *testing.T) {
	const existing = "# Guide\n\n  \nOne private test sentinel.\r\n"
	const content = `<title>Fern Studio - Pottery classes</title><h1>Welcome</h1><a href="/schedule">Book a class</a>`
	scanWith := func(guide *http.Response) report {
		r, paths := offline(t, replies{
			"/shop":     response(200, "text/html", content),
			"/llms.txt": guide,
		})
		if len(paths) != 4 || strings.Join(paths, ",") != "/robots.txt,/shop,/llms.txt,/sitemap.xml" {
			t.Fatal(paths)
		}
		return r
	}
	r := scanWith(response(200, "text/plain", existing))
	c := r.Comparison
	if c == nil || c.Identical || c.ExistingBytes != len(existing) || c.ExistingLines != 2 || c.DraftBytes != len(r.Files["llms.txt"]) {
		t.Fatalf("bad measurement %+v", c)
	}
	data, _ := json.Marshal(r)
	if strings.Contains(string(data), "sentinel") {
		t.Fatal("existing text escaped the scanner")
	}
	if !scanWith(response(200, "text/plain", r.Files["llms.txt"])).Comparison.Identical {
		t.Fatal("equality check failed")
	}
	if compareText([]byte("aa"), "bb").Identical {
		t.Fatal("equal length treated as equal content")
	}
	for _, bad := range []*http.Response{response(404, "text/plain", ""), response(503, "text/plain", ""), response(200, "text/html", "<body>fallback"), response(200, "text/plain", "")} {
		if scanWith(bad).Comparison != nil {
			t.Fatal("unreadable guide was compared")
		}
	}
}

func TestOwnerCandidatesAndUnknowns(t *testing.T) {
	r, paths := offline(t, replies{
		"/shop": response(200, "text/html", `<title>Juniper Works - Binding and repairs</title>
   <meta name="description" content="Juniper Works repairs books."><h1>Our workshop</h1>
   <a href="/privacy">Privacy</a><a href="/audit">Find the workshop</a>`),
		"/sitemap.xml": response(200, "application/xml", `<urlset><url><loc>https://shop.example/unsampled-service</loc></url></urlset>`),
	})
	if len(paths) != 4 {
		t.Fatal(paths)
	}
	for _, text := range r.Files {
		for _, token := range []string{"Juniper Works", "Binding and repairs", "Find the workshop", "https://shop.example/audit", "https://shop.example/shop", "owner confirmation", "destination not checked"} {
			if !strings.Contains(text, token) {
				t.Errorf("missing %q in %s", token, text)
			}
		}
		for _, token := range []string{"Replace all placeholders", "unsampled-service", "Europe", "United States", "BVD"} {
			if strings.Contains(text, token) {
				t.Error(token)
			}
		}
	}
	b := r.Files["business-context.md"]
	for _, token := range []string{"Observed quotations", "Suggested summary", "Unknown details", "Regions: [Confirm", "Business name: “Juniper Works”", "Offering: “Binding and repairs” (page title)"} {
		if !strings.Contains(b, token) {
			t.Error(token)
		}
	}
	blank := drafts(&page{title: "Home"}, target(t, "https://shop.example/"), false)
	if !strings.Contains(blank["business-context.md"], "No supported suggestions") || !strings.Contains(blank["llms.txt"], "[Owner") {
		t.Error(blank)
	}
	n, o := titleCandidates(&page{title: "Tableware | Fern Studio", description: "Fern Studio makes pottery."})
	if n != "Fern Studio" || o != "Tableware" {
		t.Error(n, o)
	}
}
