//go:build browser

package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"testing"
	"time"
)

// This test-only transport connects two ends of an in-memory pipe. The UI
// submits a URL through the regular handler, validations and HTTP transport.
func TestBrowser(t *testing.T) {
	n := network{
		lookup: func(_ context.Context, network, host string) ([]netip.Addr, error) {
			if network != "ip" || host != "studio.example." {
				return nil, fmt.Errorf("unexpected lookup %s", host)
			}
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		},
		dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if network != "tcp" || addr != "93.184.216.34:80" {
				return nil, fmt.Errorf("unexpected address %s", addr)
			}
			client, server := net.Pipe()
			go func() {
				defer server.Close()
				server.SetDeadline(time.Now().Add(5 * time.Second))
				req, err := http.ReadRequest(bufio.NewReader(server))
				if err != nil {
					return
				}
				if req.Host != "studio.example" || req.Header.Get("Cookie") != "" {
					return
				}
				var body string
				status := 200
				mime := "text/plain"
				switch req.URL.Path {
				case "/app":
					mime = "text/html"
					body = `<title>Loading</title><div id="app"></div><script src="/app.js"></script>`
				case "/nl":
					mime = "text/html"
					body = dutchShop
				case "/work":
					mime = "text/html"
					body = `<!doctype html><title>Fern Studio</title>
               <meta name="description" content="Handmade tableware &amp; pottery classes.">
               <h1>Small group classes</h1>
               <a href="/schedule">Class schedule</a>
               <a href="/bread">Pistolets &amp; stokbrood · Árvíztűrő tükörfúrógép</a>
               <a href="/notes">&lt;img src=x onerror=alert(1)&gt;</a>
               <script type="application/ld+json">{"@type":"Service","name":"Pottery classes"}</script>
               <script type="application/ld+json">{"broken":}</script>
               <script>alert("must not execute")</script>`
				case "/robots.txt":
					body = "User-agent: *\nDisallow: /staff\nUser-agent: GPTBot\nDisallow: /work\nSitemap: http://studio.example/pages.xml\n"
				case "/pages.xml":
					mime = "application/xml"
					body = `<urlset><url><loc>http://studio.example/work</loc></url></urlset>`
				case "/llms.txt":
					status = 503
				default:
					status = 404
				}
				fmt.Fprintf(server, "HTTP/1.1 %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", status, http.StatusText(status), mime, len(body), body)
			}()
			return client, nil
		},
	}
	srv := httptest.NewServer(app(n.get))
	defer srv.Close()
	cmd := exec.CommandContext(t.Context(), "node", "testdata/browser.cjs", srv.URL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
