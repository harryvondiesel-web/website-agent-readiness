package main

import (
	"net/url"
	"slices"
	"strings"
)

const (
	pathLink = iota + 1
	ordinaryLink
	businessLink
	actionLink
	contactLink
	orderLink
)

// Match complete words. Keep the actual quotation unchanged for the draft.
func startsWithPhrase(text string, options ...string) bool {
	for _, phrase := range options {
		if text == phrase || strings.HasPrefix(text, phrase+" ") {
			return true
		}
	}
	return false
}

// Only the observed label can suggest an action. A URL may affect a
// link's position, but a URL alone never establishes visitor intent.
func actionRank(label string) int {
	text := strings.Join(words(label), " ")
	switch {
	case text == "bestellen", text == "order", startsWithPhrase(text, "bestel", "online bestellen", "plaats een bestelling", "order online", "order now", "buy", "shop online"):
		return orderLink
	case startsWithPhrase(text, "contact", "contacteer", "neem contact", "call", "bel", "book", "boek", "reserveer", "maak een afspraak"):
		return contactLink
	case startsWithPhrase(text, "enquire", "find", "get", "join", "request", "schedule", "shop", "sign up", "start", "talk", "try", "view"):
		return actionLink
	}
	return 0
}

func linkRank(label, path string) int {
	text := strings.Join(words(label), " ")
	route := strings.Join(words(path), " ")
	both := " " + text + " " + route + " "
	for _, phrase := range []string{
		"account", "login", "log in", "sign in", "aanmelden", "inloggen", "registreren",
		"wishlist", "wish list", "favourites", "favorites", "favorieten", "favoriete producten",
		"order history", "order status", "order tracking", "order lookup", "track order", "track your order",
		"my orders", "mijn bestellingen", "bestelstatus", "bestelling volgen", "volg je bestelling",
		"geen producten", "empty cart", "empty basket",
	} {
		if strings.Contains(both, " "+phrase+" ") {
			return 0
		}
	}
	// Match navigation routes by segment so a product slug such as
	// /products/gift-basket cannot be confused with the basket itself.
	segments := strings.Split(strings.ToLower(path), "/")
	if text == "zoeken" || text == "zoek" || text == "search" || slices.Contains(segments, "zoeken") || slices.Contains(segments, "search") {
		return 0
	}
	action := actionRank(label)
	if action == orderLink {
		return action
	}
	for _, word := range []string{"cart", "basket", "winkelmand", "winkelmandje", "winkelwagen", "winkelwagentje"} {
		if slices.Contains(segments, word) || startsWithPhrase(text, word, "view "+word, "my "+word, "mijn "+word, "bekijk "+word) {
			return 0
		}
	}
	if action != 0 {
		return action
	}
	if text == "" {
		return pathLink
	}
	for _, word := range []string{
		"about", "over ons", "company", "bedrijf", "shops", "stores", "winkels", "locaties", "locations", "contact",
		"services", "diensten", "products", "producten", "assortiment", "catalog", "catalogus", "menu", "webshop", "shop", "bestellen", "order",
	} {
		if startsWithPhrase(text, word) || strings.Contains(" "+route+" ", " "+word+" ") {
			return businessLink
		}
	}
	return ordinaryLink
}

func selectLinks(anchors []link, base, source *url.URL) []link {
	type candidate struct {
		link
		rank int
	}
	var candidates []candidate
	for _, a := range anchors {
		u, err := reference(base, a.href, source)
		if err != nil || u.RawQuery != "" || u.ForceQuery || u.String() == source.String() {
			continue
		}
		label := short(a.label, 90)
		rank := linkRank(label, u.Path)
		if rank == 0 {
			continue
		}
		if label == "" {
			label = short(u.EscapedPath(), 90)
		}
		candidates = append(candidates, candidate{link{label, u.String()}, rank})
	}
	// Sort before deduplication so a later descriptive CTA can displace an
	// earlier icon pointing to the same page. Ties keep document order.
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		return b.rank - a.rank
	})
	var out []link
	seen := map[string]bool{}
	for _, c := range candidates {
		if !seen[c.href] {
			out = append(out, c.link)
			seen[c.href] = true
			if len(out) == 8 {
				break
			}
		}
	}
	return out
}

func nextLink(links []link) *link {
	for i, l := range links {
		if !strings.HasPrefix(l.label, "/") && actionRank(l.label) > 0 {
			return &links[i]
		}
	}
	return nil
}
