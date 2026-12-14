package main

import (
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const (
	maxRequests  = 8
	maxRedirects = 3
	maxBody      = 1 << 20
	maxTotal     = 4 << 20
	requestLimit = 10 * time.Second
	scanLimit    = 30 * time.Second
	product      = "BVDCheck"
)

var (
	invalidTarget = errors.New("Enter a public HTTP or HTTPS URL with no credentials and only the default port.")
	blocked       = errors.New("The address is private, reserved or otherwise outside the public network.")
	domainLabel   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	numericLabel  = regexp.MustCompile(`^(0x[0-9a-f]+|[0-9]+)$`)
	// IANA IPv6 unicast allocations, with adjacent prefixes combined.
	// Do not accept the whole 2000::/3, which also includes reserved space.
	v6Allocated = prefixes(`
	    2001::/20 2001:1200::/23 2001:1400::/22 2001:1800::/21
	    2001:2000::/19 2001:4000::/21 2001:4800::/22 2001:4c00::/23
	    2001:5000::/20 2001:8000::/18 2003::/18 2400::/11
	    2600::/12 2610::/23 2620::/23 2630::/12 2800::/12 2a00::/11 2c00::/12
	`)
	// Conservative exclusions, including special-purpose anycast and transition ranges.
	exceptions = prefixes(`
    0.0.0.0/8 10.0.0.0/8 100.64.0.0/10 127.0.0.0/8 168.63.129.16/32
    169.254.0.0/16 172.16.0.0/12 192.0.0.0/24 192.0.2.0/24 192.31.196.0/24
    192.52.193.0/24 192.88.99.0/24 192.168.0.0/16 192.175.48.0/24
    198.18.0.0/15 198.51.100.0/24 203.0.113.0/24 224.0.0.0/4 240.0.0.0/4
    2001::/23 2001:db8::/32 2002::/16 2620:4f:8000::/48 3fff::/20
   `)
)

func prefixes(list string) []netip.Prefix {
	var out []netip.Prefix
	for _, s := range strings.Fields(list) {
		out = append(out, netip.MustParsePrefix(s))
	}
	return out
}

func public(a netip.Addr) bool {
	if !a.IsGlobalUnicast() || a.Zone() != "" || a.Is4In6() {
		return false
	}
	for _, p := range exceptions {
		if p.Contains(a) {
			return false
		}
	}
	if a.Is4() {
		return true
	}
	for _, p := range v6Allocated {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func validate(raw string, origin *url.URL) (*url.URL, error) {
	if len(raw) > 2048 || strings.Contains(raw, `\`) || strings.IndexFunc(raw, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
		return nil, invalidTarget
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Opaque != "" || u.Host == "" || strings.HasSuffix(u.Host, ":") {
		return nil, invalidTarget
	}
	port := u.Port()
	if !(u.Scheme == "http" && (port == "" || port == "80") || u.Scheme == "https" && (port == "" || port == "443")) {
		return nil, invalidTarget
	}
	host := strings.ToLower(u.Hostname())
	if a, err := netip.ParseAddr(host); err == nil {
		if !public(a) {
			return nil, blocked
		}
		bracketed := strings.HasPrefix(u.Host, "[")
		u.Host = a.String()
		if a.Is6() {
			u.Host = "[" + u.Host + "]"
		} else if bracketed {
			return nil, invalidTarget
		}
	} else {
		labels := strings.Split(host, ".")
		if len(host) > 253 || len(labels) < 2 || numericLabel.MatchString(labels[len(labels)-1]) || strings.HasPrefix(u.Host, "[") {
			return nil, invalidTarget
		}
		for _, l := range labels {
			if !domainLabel.MatchString(l) {
				return nil, invalidTarget
			}
		}
		for _, suffix := range []string{".localhost", ".local", ".internal", ".home.arpa", ".onion", ".localdomain"} {
			if strings.HasSuffix("."+host, suffix) {
				return nil, blocked
			}
		}
		u.Host = host
	}
	if origin != nil && (origin.Scheme != u.Scheme || origin.Host != u.Host) {
		return nil, errors.New("Different origin. Enter the final canonical URL directly.")
	}
	u.Fragment = ""
	u.RawFragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	return u, nil
}

func reference(base *url.URL, ref string, origin *url.URL) (*url.URL, error) {
	if ref == "" || len(ref) > 2048 || strings.ContainsAny(ref, "\r\n\t\\") {
		return nil, invalidTarget
	}
	r, err := url.Parse(ref)
	if err != nil {
		return nil, invalidTarget
	}
	return validate(base.ResolveReference(r).String(), origin)
}

type exchange func(context.Context, *url.URL) (*http.Response, error)
type network struct {
	lookup func(context.Context, string, string) ([]netip.Addr, error)
	dial   func(context.Context, string, string) (net.Conn, error)
}

func realNetwork() network {
	r := &net.Resolver{PreferGo: true, StrictErrors: true}
	return network{r.LookupNetIP, (&net.Dialer{}).DialContext}
}

// Timers scheduled for the same instant need not deliver cancellation
// in parent-first order. Check the deadline itself before charging a hop.
func expired(ctx context.Context) bool {
	deadline, ok := ctx.Deadline()
	return ctx.Err() != nil || (ok && !time.Now().Before(deadline))
}

// Fresh transport per hop. No environment proxy, cookie jar, redirect handler,
// reused connection, or second hostname lookup inside the dialer.
func (n network) get(ctx context.Context, u *url.URL) (*http.Response, error) {
	host := u.Hostname()
	ip, err := netip.ParseAddr(host)
	if err != nil {
		addrs, err := n.lookup(ctx, "ip", host+".")
		if err != nil || len(addrs) == 0 {
			return nil, errors.New("DNS did not return a usable address.")
		}
		for _, a := range addrs {
			if !public(a) {
				return nil, blocked
			}
		}
		ip = addrs[0]
		// Prefer IPv4 for local machines without an IPv6 route.
		for _, a := range addrs {
			if a.Is4() {
				ip = a
				break
			}
		}
	}
	if !public(ip) {
		return nil, blocked
	}
	port := "443"
	if u.Scheme == "http" {
		port = "80"
	}
	addr := net.JoinHostPort(ip.String(), port)
	transport := &http.Transport{
		DisableKeepAlives: true, DisableCompression: true,
		MaxResponseHeaderBytes: 64 << 10,
		DialContext: func(_ context.Context, network, _ string) (net.Conn, error) {
			// Use the outer request deadline even if Transport detaches the dial.
			if expired(ctx) {
				return nil, context.DeadlineExceeded
			}
			return n.dial(ctx, "tcp", addr)
		},
	}
	// Keep the hostname in the request for Host, TLS SNI and normal certificate checks.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, invalidTarget
	}
	req.Header.Set("User-Agent", product+"/1.0 (BVD AI Core website checker)")
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := transport.RoundTrip(req)
	if err != nil {
		return nil, errors.New("Connection, HTTP or TLS verification failed.")
	}
	return resp, nil
}

type hop struct {
	URL  string `json:"url"`
	Code int    `json:"code"`
}
type resource struct {
	URL                 *url.URL
	path                []hop
	state, reason, mime string
	body                []byte
}
type session struct {
	origin          *url.URL
	get             exchange
	requests, bytes int
	timeout         time.Duration
	permitted       func(*url.URL) bool
	unsafeDNS       bool
}

func (s *session) fetch(ctx context.Context, u *url.URL) resource {
	r := resource{URL: u}
	fail := func(st, msg string) resource { r.state = st; r.reason = msg; return r }
	for redirects := 0; ; redirects++ {
		target, err := validate(r.URL.String(), s.origin)
		if err != nil {
			return fail(skipped, err.Error())
		}
		if s.unsafeDNS {
			return fail(skipped, "Scan stopped after an unsafe DNS answer.")
		}
		if expired(ctx) {
			return fail(skipped, "Scan time limit reached.")
		}
		if s.requests >= maxRequests {
			return fail(skipped, "Eight-request budget exhausted.")
		}
		if s.bytes >= maxTotal {
			return fail(skipped, "4 MiB scan budget exhausted.")
		}
		if s.permitted != nil && target.Path != "/robots.txt" && !s.permitted(target) {
			return fail(skipped, "Disallowed for "+product+" by robots.txt.")
		}
		s.requests++
		c, cancel := context.WithTimeout(ctx, s.timeout)
		resp, err := s.get(c, target)
		h := hop{URL: target.String()}
		if resp != nil {
			h.Code = resp.StatusCode
		}
		r.path = append(r.path, h)
		if err != nil {
			s.unsafeDNS = errors.Is(err, blocked)
			if expired(c) {
				err = errors.New("Request or scan deadline reached.")
			}
			cancel()
			return fail(unreachable, err.Error())
		}
		r.mime = resp.Header.Get("Content-Type")
		if h.Code == http.StatusOK {
			r.body, err = s.read(resp)
			if expired(c) {
				err = errors.New("Request or scan deadline reached.")
			}
		}
		resp.Body.Close()
		cancel()
		if err != nil {
			return fail(unreachable, err.Error())
		}
		switch h.Code {
		case 200:
			return r
		case 404, 410:
			return fail(missing, fmt.Sprintf("The server returned HTTP %d.", h.Code))
		case 301, 302, 303, 307, 308:
			if redirects >= maxRedirects {
				return fail(unreachable, "Stopped after three redirects.")
			}
			next, e := reference(target, resp.Header.Get("Location"), s.origin)
			if e != nil {
				return fail(unreachable, "Redirect refused. "+e.Error())
			}
			r.URL = next
		default:
			return fail(unreachable, fmt.Sprintf("HTTP %d did not provide a complete resource.", h.Code))
		}
	}
}

// Charge bytes as they arrive, even on a failed or incomplete stream. Never
// retain more than the remaining decoded budget. An exact unknown-length
// boundary without EOF is conservatively rejected instead of reading past it.
func (s *session) read(resp *http.Response) ([]byte, error) {
	left := min(maxBody, maxTotal-s.bytes)
	limitErr := errors.New("Response reached the 1 MiB resource or 4 MiB scan limit.")
	var reader io.Reader = resp.Body
	encoding := strings.ToLower(strings.TrimSpace(strings.Join(resp.Header.Values("Content-Encoding"), ",")))
	known := resp.ContentLength
	switch encoding {
	case "", "identity":
		if known > int64(left) {
			return nil, limitErr
		}
	case "gzip":
		z, err := gzip.NewReader(io.LimitReader(resp.Body, maxBody+64*1024))
		if err != nil {
			return nil, errors.New("Invalid gzip response.")
		}
		defer z.Close()
		reader = z
		known = -1
	default:
		return nil, errors.New("Unsupported content encoding.")
	}
	out := make([]byte, 0, min(left, 32768))
	buf := make([]byte, 32768)
	for len(out) < left {
		n, err := reader.Read(buf[:min(len(buf), left-len(out))])
		s.bytes += n
		out = append(out, buf[:n]...)
		if err == io.EOF {
			return out, nil
		}
		if err != nil || n == 0 {
			return nil, errors.New("Incomplete or corrupt response.")
		}
	}
	if known == int64(len(out)) {
		return out, nil
	}
	return nil, limitErr
}
