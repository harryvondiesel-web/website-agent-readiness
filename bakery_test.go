package main

import (
	"slices"
	"strings"
	"testing"
)

// Synthetic page. Repeated title and heading text are not independent
// product evidence. A useful labelled link comes after the old cutoff.
const dutchShop = `<!doctype html><html lang="nl"><title>De Spar - Met liefde voor elk moment</title>
<h1>Met liefde voor elk moment</h1>
<a href="/webshop/zoeken">Zoeken</a>
<a href="/aanmelden">Aanmelden</a>
<a href="/winkelmandje">Geen producten</a>
<a href="/mijn-account/favorieten">Favoriete producten</a>
<a href="/webshop"></a>
<a href="/a">Nieuws</a><a href="/b">Pers</a><a href="/c">Blog</a>
<a href="/d">Archief</a><a href="/e">FAQ</a><a href="/f">Vacatures</a>
<a href="/g">Voorwaarden</a><a href="/h">Privacy</a>
<a href="/producten">Onze producten</a><a href="/over-ons">Over ons</a>
<a href="/contact">Contact</a><a href="/webshop#shop"><span>Bestel</span> online</a>
<a href="/private?token=hidden">Bestel nu</a><a href="https://other.example/">Order online</a>
</html>`

func TestSloganIsNotAnOffering(t *testing.T) {
	for _, text := range []string{
		dutchShop,
		`<title>Acme | Better futures together</title><meta name="description" content="We build better futures together.">`,
		`<title>Acme | Bicycle repairs</title><meta name="description" content="Acme repairs watches.">`,
		`<title>Atelier | Samen voor morgen</title><h1>Samen voor morgen</h1><meta name="description" content="Wij bouwen samen voor morgen."><script type="application/ld+json">{"@type":"Offer"}</script>`,
		`<title>Evergreen | Always by your side</title><meta name="description" content="Always by your side"><h1>Always by your side</h1>`,
		`<title>Evergreen | We build better futures</title><meta name="description" content="We build better futures every day.">`,
		`<title>De Spar</title><meta name="description" content="Voor elk moment van je dag.">`,
		`<title>De Spar - Vandaag maken we het verschil</title><meta name="description" content="Vandaag maken we het verschil.">`,
	} {
		r, _ := offline(t, replies{"/shop": response(200, "text/html", text)})
		b, g := r.Files["business-context.md"], r.Files["llms.txt"]
		if !strings.Contains(g, "Offering unknown") || !strings.Contains(b, "Offering: [Owner") || strings.Contains(b, "Offering: “") {
			t.Errorf("unconfirmed copy became a product or service: %s", g)
		}
	}
	r, _ := offline(t, replies{"/shop": response(200, "text/html", dutchShop+`<script type="application/ld+json">{"@type":"Service","name":"Fietsherstelling"}</script>`)})
	for _, file := range r.Files {
		if !strings.Contains(file, "Offering: “Service · Fietsherstelling” (structured data)") {
			t.Error(file)
		}
	}
	if !strings.Contains(r.Files["business-context.md"], "First heading: “Met liefde voor elk moment”") {
		t.Error("lost original heading")
	}
}

func TestOfferingFromSeparatePageEvidence(t *testing.T) {
	const content = `<title>North | Booking software for independent hotels</title>
	<meta name="description" content="North builds booking software."><h1>For independent hotels</h1>
	<script type="application/ld+json">{"@type":"Offer"}</script>`
	r, _ := offline(t, replies{"/shop": response(200, "text/html", content)})
	for _, file := range r.Files {
		if !strings.Contains(file, "Offering: “Booking software for independent hotels” (page title)") {
			t.Error(file)
		}
	}
}

func TestRankBeforeCutoffAndDutchAction(t *testing.T) {
	r, paths := offline(t, replies{"/shop": response(200, "text/html", dutchShop)})
	if !slices.Equal(paths, []string{"/robots.txt", "/shop", "/llms.txt", "/sitemap.xml"}) {
		t.Fatal(paths)
	}
	for _, file := range r.Files {
		_, observed, ok := strings.Cut(file, "## Observed links")
		if !ok || strings.Count(observed, "](<") != 9 || strings.Count(observed, "/webshop>") != 1 {
			t.Fatal(file)
		}
		for _, useful := range []string{"[Bestel online]", "[Over ons]", "[Onze producten]", "[Contact]"} {
			if !strings.Contains(observed, useful) || strings.Index(observed, useful) > strings.Index(observed, "[Nieuws]") {
				t.Errorf("lost or buried %s in %s", useful, observed)
			}
		}
		for _, noise := range []string{"/zoeken", "/aanmelden", "/winkelmandje", "favorieten", "other.example", "token="} {
			if strings.Contains(file, noise) {
				t.Error(noise, file)
			}
		}
		if !strings.Contains(strings.ToLower(file), "next step: [bestel online](<https://shop.example/webshop>)") ||
			!strings.Contains(file, "destination not checked") || !strings.Contains(file, "owner confirmation") {
			t.Error(file)
		}
	}
}

func TestOrderActionsAndUtilityLinks(t *testing.T) {
	for _, label := range []string{"Bestel online", "ONLINE BESTELLEN", "Bestel nu", "Order online"} {
		content := `<title>Store</title><a href="/search">Search</a><a href="/sign-in">Log in</a>
        <a href="/cart">View cart</a><a href="/favourites">Favourites</a>
        <a href="/order-status">Order status</a><a href="/track">Order tracking</a>
        <a href="/products/gift-basket">Gift baskets</a>
        <a href="/orders">Order history</a><a href="/contact">Contact</a>
        <a href="/order">` + label + `</a>`
		r, _ := offline(t, replies{"/shop": response(200, "text/html", content)})
		g := r.Files["llms.txt"]
		if !strings.Contains(g, "Possible next step: ["+label+"](<https://shop.example/order>)") ||
			!strings.Contains(g, "[Gift baskets]") || strings.Contains(g, "Order status") || strings.Contains(g, "Order tracking") ||
			strings.Contains(g, "View cart") || strings.Contains(g, "Order history") || strings.Count(g, "- [") != 4 {
			t.Error(g)
		}
	}
}

func TestScopedJSONLDFindingsAndAdvice(t *testing.T) {
	r, _ := offline(t, replies{"/shop": response(200, "text/html", dutchShop+`<div itemscope property="name">Name</div><script>void 0</script>`)})
	j, p := find(t, r, "json"), find(t, r, "page")
	if j.State != missing || !strings.Contains(j.Name, "JSON-LD") || j.Evidence != "No JSON-LD found in the fetched HTML." ||
		p.State != review || !strings.Contains(p.Evidence, "No meta description") {
		t.Error(j, p)
	}
	for _, check := range []struct {
		f    finding
		want []string
	}{
		{p, []string{"CMS", "SEO", "meta description", "developer"}},
		{j, []string{"schema", "developer", "verified"}},
	} {
		data := check.f.Advice
		for _, word := range check.want {
			if !strings.Contains(data, word) {
				t.Errorf("missing %q in %s", word, data)
			}
		}
	}
	for _, c := range []struct {
		code        int
		html, state string
	}{
		{200, `<script type="application/ld+json">{bad}</script>`, review},
		{503, `<title>ignored</title>`, skipped},
		{200, `<script type="application/ld+json">{"@type":"Product"}</script>`, present},
	} {
		r, _ := offline(t, replies{"/shop": response(c.code, "text/html", c.html)})
		got := find(t, r, "json")
		if got.State != c.state || got.Evidence == j.Evidence || got.Advice != "" {
			t.Error(got)
		}
	}
}
