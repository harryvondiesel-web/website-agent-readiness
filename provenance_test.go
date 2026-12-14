package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestAPIReportSourceIsolation(t *testing.T) {
	calls := 0
	fail := false
	handler := app(func(_ context.Context, u *url.URL) (*http.Response, error) {
		calls++
		if fail {
			return nil, errors.New("test transport unavailable")
		}
		if u.Path == "/" {
			return response(200, "text/html", `<title>Transport sentinel</title>`), nil
		}
		return response(404, "text/plain", ""), nil
	})
	check := func(endpoint, input string, demo bool, want string) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"url": input})
		req := httptest.NewRequest("POST", "http://127.0.0.1:4173"+endpoint, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-BVD-Check", "1")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		var r report
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &r) != nil {
			t.Fatalf("%d: %s", w.Code, w.Body.String())
		}
		if r.Demo != demo || (demo && r.URL != demoSite) || (!demo && r.URL != input) {
			t.Fatalf("wrong provenance: %+v", r)
		}
		for _, name := range []string{"llms.txt", "business-context.md"} {
			text := r.Files[name]
			if !strings.Contains(text, want) || strings.Contains(text, "DEMO FIXTURE") != demo ||
				strings.Contains(text, "Linden Cycle Works") != demo {
				t.Fatalf("mixed %s: %s", name, text)
			}
		}
		if fail && !demo && (find(t, r, "page").State != unreachable || find(t, r, "json").State != skipped) {
			t.Fatal("transport failure became page evidence", r)
		}
	}
	check("/api/demo", "https://shop.example/", true, "Fictional example")
	if calls != 0 {
		t.Fatal("demo used the normal exchange")
	}
	// The entered hostname cannot select fixture data.
	check("/api/scan", demoSite, false, "Transport sentinel")
	if calls != 4 {
		t.Fatal("normal endpoint did not use the supplied exchange", calls)
	}
	fail = true
	check("/api/scan", "https://shop.example/", false, "[Owner")
	before := calls
	check("/api/demo", "https://shop.example/", true, "Fictional example")
	if calls != before {
		t.Fatal("demo used the failing normal exchange")
	}
}

func TestDraftEntitiesAndAccents(t *testing.T) {
	const content = `<title>Árvíztűrő &amp; műhely</title>
<meta name="description" content="Pistolets &amp; stokbrood · Árvízt&#369;rő tükörfúrógép">
<h1>Árvíztűrő &#38; műhely</h1>
<a href="/bread">Pistolets &#x26; stokbrood</a>
<a href="/literal">Keep &amp;amp; literally</a>
<a href="/notes">&lt;img src=x onerror=alert(1)&gt; [inject](file)</a>
<script type="application/ld+json">{"@type":"Service","name":"Raw &amp; JSON"}</script>`
	u := target(t, "https://shop.example/")
	p, err := parsePage(resource{URL: u, mime: "text/html", body: []byte(content)})
	if err != nil || p.title != "Árvíztűrő & műhely" || p.heading != p.title ||
		p.description != "Pistolets & stokbrood · Árvíztűrő tükörfúrógép" {
		t.Fatalf("HTML entities were not decoded once: %+v, %v", p, err)
	}
	if p.offerings[0] != "Service · Raw &amp; JSON" {
		t.Fatal("raw JSON-LD was HTML-decoded", p.offerings)
	}
	for name, text := range drafts(&p, u, false) {
		for _, want := range []string{"Pistolets & stokbrood", "Árvíztűrő tükörfúrógép", "Árvíztűrő & műhely", "Keep &amp; literally", "Raw &amp; JSON", "&lt;img", `\[inject\]`} {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q: %s", name, want, text)
			}
		}
		for _, bad := range []string{"Pistolets &amp; stokbrood", "&amp;amp;", "<img", "<script"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s contains %q", name, bad)
			}
		}
	}
}
