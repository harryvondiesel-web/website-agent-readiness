package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func target(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := validate(raw, nil)
	if err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return u
}
func response(code int, mime, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {mime}}, Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(body))}
}
func redirect(location string) *http.Response {
	r := response(302, "text/plain", "")
	r.Header.Set("Location", location)
	return r
}
func newSession(t *testing.T, get exchange) *session {
	return &session{origin: target(t, "https://shop.example/"), get: get, timeout: requestLimit}
}

func TestAddressPolicy(t *testing.T) {
	for _, s := range strings.Fields(`0.0.0.0 0.1.1.1 127.0.0.1 127.255.255.255 10.1.2.3 172.31.9.9 192.168.9.9
    168.63.129.16 100.100.100.200 100.64.0.0 100.127.255.255 169.254.169.254 169.254.170.2
    192.0.0.9 192.0.2.9 192.31.196.8 192.52.193.4 192.88.99.1 192.175.48.1
    198.18.0.1 198.19.255.255 198.51.100.42 203.0.113.8 224.3.2.1 240.0.0.1 255.255.255.255
    :: ::1 ::127.0.0.1 ::ffff:127.0.0.1 ::ffff:8.8.8.8 64:ff9b::a9fe:a9fe 64:ff9b:1::1
    100::1 2001:db8::1 2001::1 2001:2::1 2001:20::1 2002:7f00:1:: 2620:4f:8000::1
    2d00::1 2e00::1 3000::1 3ffe::1 3fff:123::5 5f00::1 fc00::1 fd00:ec2::254 fe80::1 fec0::1 ff02::1`) {
		ip := netip.MustParseAddr(s)
		if public(ip) {
			t.Errorf("accepted %s", ip)
		}
		host := s
		if ip.Is6() {
			host = "[" + host + "]"
		}
		if _, err := validate("http://"+host, nil); err == nil {
			t.Errorf("accepted literal %s", host)
		}
	}
	for _, raw := range []string{"", "ftp://shop.example/", "http://alice:pw@shop.example/", "http://@shop.example", "https://shop.example:80", "http://shop.example:443", "https://shop.example:8443", "http://shop.example:", "http://127.1", "http://2130706433", "http://0x7f000001", "http://0177.0.0.1", "http://localhost", "http://x.localhost", "http://metadata.google.internal", "http://printer.local", "http://[fe80::1%25en0]", "http://other.example\\@shop.example", "https://bad host.example", "https://shop.example/\n", "https://shop.example/" + strings.Repeat("x", 2048)} {
		if _, err := validate(raw, nil); err == nil {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, raw := range []string{"https://example.com:443", "http://shop.example:80/", "https://8.8.8.8/", "https://[2606:4700:4700::1111]/"} {
		target(t, raw)
	}
	if got := target(t, "HTTPS://SHOP.EXAMPLE:443/start#top").String(); got != "https://shop.example/start" {
		t.Fatal(got)
	}
}

func TestMixedDNSFailsBeforeDial(t *testing.T) {
	good := netip.MustParseAddr("93.184.216.34")
	for _, bad := range []string{"10.0.0.1", "169.254.169.254", "::1", "fc00::1", "::ffff:8.8.8.8", "::ffff:10.1.1.1", "2001:db8::42"} {
		b := netip.MustParseAddr(bad)
		for _, ips := range [][]netip.Addr{{good, b}, {b, good}, {b}, nil} {
			n := network{
				lookup: func(context.Context, string, string) ([]netip.Addr, error) { return ips, nil },
				dial: func(context.Context, string, string) (net.Conn, error) {
					t.Error("unexpected dial")
					return nil, blocked
				},
			}
			if _, e := n.get(t.Context(), target(t, "https://shop.example/")); e == nil {
				t.Errorf("accepted %v", ips)
			}
		}
	}
}

func TestPinnedDialAndRebindingOnRedirect(t *testing.T) {
	var lookups, dials atomic.Int32
	reqs := make(chan *http.Request, 1)
	n := network{
		lookup: func(_ context.Context, network, host string) ([]netip.Addr, error) {
			if network != "ip" || host != "shop.example." {
				t.Errorf("invalid lookup %s %s", network, host)
			}
			ip := "93.184.216.34"
			if lookups.Add(1) > 1 {
				ip = "169.254.169.254"
			}
			return []netip.Addr{netip.MustParseAddr(ip)}, nil
		},
		dial: func(_ context.Context, network, addr string) (net.Conn, error) {
			if network != "tcp" || addr != "93.184.216.34:80" || dials.Add(1) > 1 {
				return nil, fmt.Errorf("unpinned dial to %s", addr)
			}
			client, server := net.Pipe()
			go func() {
				defer server.Close()
				req, _ := http.ReadRequest(bufio.NewReader(server))
				reqs <- req
				io.WriteString(server, "HTTP/1.1 302 Found\r\nLocation: /next\r\nSet-Cookie: x=1\r\nContent-Length: 0\r\n\r\n")
			}()
			return client, nil
		},
	}
	u := target(t, "http://shop.example/")
	s := session{origin: u, get: n.get, timeout: requestLimit}
	r := s.fetch(t.Context(), u)
	if r.state != unreachable || r.reason != blocked.Error() || lookups.Load() != 2 || dials.Load() != 1 || len(r.path) != 2 {
		t.Fatalf("%+v, lookups %d, dials %d", r, lookups.Load(), dials.Load())
	}
	req := <-reqs
	if req == nil || req.Host != "shop.example" || req.Header.Get("Cookie") != "" || req.Header.Get("Authorization") != "" || req.Header.Get("Referer") != "" {
		t.Fatal("unexpected request headers")
	}
}

func TestTLSHostnameAndUntrustedCertificate(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"shop.example"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	sni := make(chan string, 1)
	n := network{
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("2606:4700:4700::1111")}, nil
		},
		dial: func(_ context.Context, network, addr string) (net.Conn, error) {
			if addr != "[2606:4700:4700::1111]:443" {
				t.Errorf("unexpected dial %s", addr)
			}
			a, b := net.Pipe()
			go func() {
				defer b.Close()
				b.SetDeadline(time.Now().Add(3 * time.Second))
				c := tls.Server(b, &tls.Config{GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
					sni <- hello.ServerName
					return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
				}})
				if c.Handshake() == nil {
					io.WriteString(c, "HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n")
				}
			}()
			return a, nil
		},
	}
	s := newSession(t, n.get)
	r := s.fetch(t.Context(), s.origin)
	if r.state != unreachable || !strings.Contains(r.reason, "TLS") {
		t.Fatalf("untrusted certificate accepted: %+v", r)
	}
	select {
	case name := <-sni:
		if name != "shop.example" {
			t.Fatalf("SNI %s", name)
		}
	default:
		t.Fatal("no ClientHello")
	}
}

func TestRedirectPolicyAndBudgets(t *testing.T) {
	for _, loc := range []string{"https://other.example/", "//else.example", "http://shop.example/", "https://shop.example:8443/", "https://user@shop.example/", "http://169.254.169.254/", "https://[::1]/", "file:///etc/hosts", "", "https://%zz"} {
		s := newSession(t, func(context.Context, *url.URL) (*http.Response, error) { return redirect(loc), nil })
		r := s.fetch(t.Context(), s.origin)
		if r.state != unreachable || s.requests != 1 || r.path[0].Code != 302 {
			t.Errorf("%s: %+v", loc, r)
		}
	}
	s := newSession(t, func(_ context.Context, u *url.URL) (*http.Response, error) { return redirect(u.Path + "x"), nil })
	r := s.fetch(t.Context(), s.origin)
	if s.requests != 4 || len(r.path) != 4 || r.URL.Path != "/xxx" || r.state != unreachable {
		t.Fatal(r)
	}
	s.fetch(t.Context(), s.origin)
	if r := s.fetch(t.Context(), s.origin); r.state != skipped || s.requests != 8 || len(r.path) > 0 {
		t.Fatal("request cap")
	}
	s = newSession(t, func(_ context.Context, u *url.URL) (*http.Response, error) {
		if u.Path == "/xxx" {
			return response(200, "text/plain", "ok"), nil
		}
		return redirect("https://SHOP.example:443" + u.Path + "x"), nil
	})
	if r := s.fetch(t.Context(), s.origin); string(r.body) != "ok" || len(r.path) != 4 {
		t.Fatal("third redirect must be usable")
	}
}

func TestStreamingLimits(t *testing.T) {
	raw := strings.Repeat("A", maxBody*2)
	s := newSession(t, nil)
	source := strings.NewReader(raw)
	resp := response(200, "text/plain", "")
	resp.ContentLength = -1
	resp.Body = io.NopCloser(source)
	if b, err := s.read(resp); err == nil || len(b) != 0 || s.bytes != maxBody || source.Len() != maxBody {
		t.Fatal("unbounded read")
	}
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	io.WriteString(writer, raw)
	writer.Close()
	resp = response(200, "text/plain", compressed.String())
	resp.Header.Set("Content-Encoding", "gzip")
	if b, err := s.read(resp); err == nil || len(b) != 0 || s.bytes != 2*maxBody {
		t.Fatal("gzip limit")
	}
	for i := 0; i < 2; i++ {
		if b, err := s.read(response(200, "text/plain", raw[:maxBody])); err != nil || len(b) != maxBody {
			t.Fatalf("exact boundary: %v", err)
		}
	}
	if r := s.fetch(t.Context(), s.origin); r.state != skipped || s.bytes != 4<<20 || s.requests != 0 {
		t.Fatal("aggregate limit")
	}
	s.bytes = maxTotal - 17
	resp = response(200, "text/plain", raw)
	resp.ContentLength = -1
	if b, err := s.read(resp); err == nil || len(b) != 0 || s.bytes != maxTotal {
		t.Fatal("unused partial budget")
	}
	s.bytes = 0
	resp = response(200, "text/plain", raw)
	if _, err := s.read(resp); err == nil || s.bytes != 0 {
		t.Fatal("declared oversized body should be refused early")
	}
	resp = response(200, "text/plain", "bad data")
	resp.Header.Set("Content-Encoding", "gzip")
	if _, err := s.read(resp); err == nil {
		t.Error("invalid gzip")
	}
	resp.Header.Set("Content-Encoding", "br")
	if _, err := s.read(resp); err == nil {
		t.Error("unsupported encoding")
	}
}

func TestRequestAndScanDeadlines(t *testing.T) {
	if requestLimit != 10*time.Second || scanLimit != 30*time.Second {
		t.Fatal("incorrect limits")
	}
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), scanLimit)
		defer cancel()
		n := network{lookup: func(c context.Context, _, _ string) ([]netip.Addr, error) {
			<-c.Done()
			return nil, errors.New("stalled DNS")
		}}
		s := newSession(t, n.get)
		for i := 1; i <= 3; i++ {
			r := s.fetch(ctx, s.origin)
			if r.state != unreachable || time.Since(start) != time.Duration(i)*10*time.Second || !strings.Contains(r.reason, "deadline") {
				t.Fatal(r, time.Since(start))
			}
		}
		if r := s.fetch(ctx, s.origin); r.state != skipped || time.Since(start) != 30*time.Second || s.requests != 3 {
			t.Fatalf("scan cap: elapsed %v, requests %d, resource %+v", time.Since(start), s.requests, r)
		}
	})
}
