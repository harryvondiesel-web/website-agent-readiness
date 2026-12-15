package main

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

// Treat extracted strings as short, single-line quotations, never Markdown
// structure. HTML text is already entity-decoded by the tokenizer; keep
// ampersands readable in the plain-text preview and UTF-8 downloads.
// Link destinations are separately validated, observed URLs.
var escape = strings.NewReplacer(
	"\\", "\\\\", "<", "&lt;", ">", "&gt;", "[", "\\[", "]", "\\]",
	"*", "\\*", "_", "\\_", "`", "\\`", "#", "\\#", "|", "\\|", "!", "\\!", "~", "\\~",
)
var urlEscape = strings.NewReplacer("<", "%3C", ">", "%3E", "\"", "%22", "`", "%60", "&", "&amp;")

// Suggest only fragments of text already present on the inspected page.
// A title can put the brand on either side. Use a matching opening in
// the description as a clue and let the owner resolve ambiguity.
func titleCandidates(p *page) (name, offer string) {
	name = p.title
	for _, sep := range []string{" | ", " — ", " – ", " - ", " · "} {
		left, right, ok := strings.Cut(p.title, sep)
		if !ok || left == "" || right == "" {
			continue
		}
		name, offer = left, right
		if strings.HasPrefix(strings.ToLower(p.description), strings.ToLower(right)+" ") || strings.EqualFold(left, "home") {
			name, offer = right, left
		}
		break
	}
	candidate := func(s string) string {
		switch strings.ToLower(s) {
		case "home", "homepage", "welcome", "contact", "about", "index", "untitled":
			return ""
		}
		return s
	}
	return candidate(name), candidate(offer)
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// A title is weak evidence. Accept a named activity only when the page
// describes doing it, including any object that qualifies the activity.
// For other titles require an offer type and corroboration split across
// the heading and description. A repeated tagline is not corroboration.
func supportedTitle(fragment string, p *page) bool {
	title := words(fragment)
	desc, heading := words(p.description), words(p.heading)
	if len(title) == 0 || len(title) > 8 || len(desc) == 0 || strings.ContainsAny(fragment, "!?…") {
		return false
	}
	for _, w := range desc {
		switch w {
		case "not", "never", "no", "geen", "niet", "nooit":
			return false
		}
	}
	for i, w := range desc {
		if i == 0 || i+1 == len(desc) || w != title[len(title)-1] {
			continue
		}
		switch w {
		case "repairs", "installs", "maintains", "repareert", "installeert", "onderhoudt":
			// A bare verb, a pair of activities, or an explicitly
			// matching object (e.g. "bicycle repairs" / "repairs bicycles").
			if len(title) == 1 || (len(title) == 3 && title[1] == "and" && strings.HasSuffix(title[0], "ing")) {
				return true
			}
			if len(title) == 2 && strings.TrimSuffix(title[0], "s") == strings.TrimSuffix(desc[i+1], "s") {
				return true
			}
		}
	}
	if !slices.Contains(p.types, "Offer") && !slices.Contains(p.types, "OfferCatalog") {
		return false
	}
	inDescription, inHeading := 0, 0
	for _, w := range title {
		switch w {
		case "for", "voor", "and", "en":
			continue
		}
		d, h := slices.Contains(desc, w), slices.Contains(heading, w)
		switch {
		case !d && !h:
			return false
		case d && !h:
			inDescription++
		case h && !d:
			inHeading++
		}
	}
	return inDescription >= 2 && inHeading >= 1
}

func citedLink(l link) string {
	return fmt.Sprintf("[%s](<%s>)", escape.Replace(l.label), urlEscape.Replace(l.href))
}

func drafts(p *page, source *url.URL, demo bool) map[string]string {
	warning := "DRAFT — Owner review required. Verify every claim and link before publishing."
	if demo {
		warning = "DEMO FIXTURE — Fictional example. Do not publish. " + warning
	}
	facts := "No usable page was retrieved. No business facts or links were extracted.\n"
	links := "- [Owner to add verified public links]\n"
	var name, offer, step, description, sourceLink string
	if p != nil {
		src := urlEscape.Replace(source.String())
		sourceLink = "[Source page](<" + src + ">)"
		var fragment string
		name, fragment = titleCandidates(p)
		name = escape.Replace(name)
		var b strings.Builder
		fmt.Fprintf(&b, "Source page: <%s>\n\n", src)
		if p.title != "" {
			fmt.Fprintf(&b, "- Page title: “%s”\n", escape.Replace(p.title))
		}
		if p.heading != "" {
			fmt.Fprintf(&b, "- First heading: “%s”\n", escape.Replace(p.heading))
		}
		if p.description != "" {
			description = escape.Replace(p.description)
			fmt.Fprintf(&b, "- Source page meta description: “%s”\n", description)
		}
		for _, item := range p.offerings {
			fmt.Fprintf(&b, "- Structured data (JSON-LD, the page’s machine-readable labels): “%s”\n", escape.Replace(item))
		}
		facts = b.String()
		if len(p.offerings) > 0 {
			offer = "“" + escape.Replace(p.offerings[0]) + "” (structured data)"
		} else if supportedTitle(fragment, p) {
			offer = "“" + escape.Replace(fragment) + "” (page title)"
		}
		if l := nextLink(p.links); l != nil {
			step = citedLink(*l) + " (link on the source page, destination not checked"
			if actionRank(l.label) == orderLink {
				step += ", checkout not tested"
			}
			step += ")"
		}
		links = "- " + sourceLink + "\n"
		for _, l := range p.links {
			links += "- " + citedLink(l) + "\n"
		}
	}
	title := name
	var suggestions, unknown strings.Builder
	if name != "" {
		fmt.Fprintf(&suggestions, "- Business name: “%s” (page title)\n", name)
	} else {
		title = "[Owner to confirm the public business name]"
		unknown.WriteString("- Business name: [Owner to confirm the public name]\n")
	}
	if offer != "" {
		suggestions.WriteString("- Offering: " + offer + "\n")
	} else {
		unknown.WriteString("- Offering: [Owner to describe the product or service and provide a public source]\n")
	}
	if step != "" {
		suggestions.WriteString("- Next step: " + step + "\n")
	} else {
		unknown.WriteString("- Next step: [Owner to choose and verify a contact, booking or other relevant page]\n")
	}
	unknown.WriteString("- Audience: [Identify the intended customers and confirm any restrictions]\n- Regions: [Confirm where this offering is available]\n")
	if suggestions.Len() == 0 {
		suggestions.WriteString("No supported suggestions. Ask the owner for the details below.\n")
	}

	var guide strings.Builder
	fmt.Fprintf(&guide, "# %s\n\n", title)
	if description != "" {
		fmt.Fprintf(&guide, "> Source page meta description: “%s”\n\n", description)
	}
	fmt.Fprintf(&guide, "%s\n\n## Suggested summary for owner confirmation\n\n", warning)
	if name != "" {
		guide.WriteString("Suggested name taken from the page title.\n\n")
	}
	if offer != "" {
		guide.WriteString("Offering: " + offer + "\n\n")
	} else {
		guide.WriteString("Offering unknown. [Owner to add a sourced summary]\n\n")
	}
	if step != "" {
		guide.WriteString("Possible next step: " + step + "\n\n")
	}
	guide.WriteString("## Observed links\n\n" + links)
	business := fmt.Sprintf("# Business context\n\n%s\n\n## Observed quotations\n\n%s\n## Suggested summary for owner confirmation\n\n%s\n## Unknown details for the owner\n\n%s\n## Observed links\n\n%s", warning, facts, suggestions.String(), unknown.String(), links)
	return map[string]string{"llms.txt": guide.String(), "business-context.md": business}
}
