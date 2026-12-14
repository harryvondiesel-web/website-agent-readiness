package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

type rule struct {
	allow   bool
	pattern string
}
type group struct {
	agents []string
	rules  []rule
}
type robots struct {
	groups            []group
	maps              []string
	mapCount, ignored int
}

func parseRobots(body []byte) (robots, error) {
	var p robots
	if !utf8.Valid(body) {
		return p, fmt.Errorf("Expected UTF-8 robots.txt.")
	}
	var g *group
	count := 0
	text := strings.TrimPrefix(strings.ReplaceAll(string(body), "\r", "\n"), "\ufeff")
	for line := range strings.SplitSeq(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		count++
		if count > 10000 || len(line) > 4096 {
			return p, fmt.Errorf("Robots file exceeds the parser’s line limits.")
		}
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			p.ignored++
			continue
		}
		val = strings.TrimSpace(val)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "user-agent":
			if val == "" {
				p.ignored++
				continue
			}
			if g == nil || len(g.rules) > 0 {
				p.groups = append(p.groups, group{})
				g = &p.groups[len(p.groups)-1]
			}
			g.agents = append(g.agents, strings.ToLower(val))
		case "allow", "disallow":
			if g == nil || val != "" && !strings.HasPrefix(val, "/") {
				p.ignored++
				continue
			}
			g.rules = append(g.rules, rule{strings.EqualFold(strings.TrimSpace(key), "allow"), val})
		case "sitemap":
			p.mapCount++
			if len(p.maps) < 8 {
				p.maps = append(p.maps, val)
			}
		}
	}
	if count > 0 && len(p.groups) == 0 && p.mapCount == 0 {
		return p, fmt.Errorf("No recognizable user-agent or sitemap lines.")
	}
	return p, nil
}

// Compare percent-encoded unreserved characters as their literal equivalents.
// Keep escaped separators separate from literal path separators.
func normalizePath(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '%' && i+2 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				i += 2
				c = byte(n)
				if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~", rune(c))) {
					fmt.Fprintf(&b, "%%%02X", c)
					continue
				}
			}
		}
		if c >= 128 {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func matches(pattern, path string) bool {
	anchored := strings.HasSuffix(pattern, "$")
	pattern = strings.TrimSuffix(pattern, "$")
	parts := strings.Split(pattern, "*")
	if !strings.HasPrefix(path, parts[0]) {
		return false
	}
	path = path[len(parts[0]):]
	if len(parts) == 1 {
		return !anchored || path == ""
	}
	for i, s := range parts[1:] {
		if anchored && i == len(parts)-2 {
			return strings.HasSuffix(path, s)
		}
		pos := strings.Index(path, s)
		if pos < 0 {
			return false
		}
		path = path[pos+len(s):]
	}
	return true
}

func (p robots) decision(agent string, u *url.URL) (bool, string) {
	path := normalizePath(u.RequestURI())
	if path == "/robots.txt" {
		return true, "allowed · implicit /robots.txt access"
	}
	pick := func(name string) []*group {
		var out []*group
		for i, g := range p.groups {
			for _, a := range g.agents {
				if a == name {
					out = append(out, &p.groups[i])
					break
				}
			}
		}
		return out
	}
	label := agent
	groups := pick(strings.ToLower(agent))
	if len(groups) == 0 {
		groups = pick("*")
		label = "*"
	}
	if len(groups) == 0 {
		return true, "allowed · no applicable group"
	}
	size := -1
	best := rule{allow: true}
	for _, g := range groups {
		for _, r := range g.rules {
			if r.pattern == "" {
				continue
			}
			pattern := normalizePath(r.pattern)
			if len(pattern) < size || !matches(pattern, path) {
				continue
			}
			if len(pattern) > size || r.allow {
				best = r
				size = len(pattern)
			}
		}
	}
	if size < 0 {
		return true, "allowed · " + label + " group, no matching restriction"
	}
	action := "Disallow"
	if best.allow {
		action = "Allow"
	}
	return best.allow, fmt.Sprintf("%s group · %s %s", label, action, short(best.pattern, 120))
}
