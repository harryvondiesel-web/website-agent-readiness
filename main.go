package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:embed web/* LICENSE
var assets embed.FS

func app(get exchange) http.Handler {
	mux := http.NewServeMux()
	for _, file := range []string{"index.html", "style.css", "app.js", "mark.svg", "diagram.svg", "LICENSE"} {
		route := "/" + file
		if file == "index.html" {
			route = "/{$}"
		}
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			path := "web/" + file
			if file == "LICENSE" {
				path = file
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			}
			http.ServeFileFS(w, r, assets, path)
		})
	}
	slots := make(chan struct{}, 2)
	api := func(w http.ResponseWriter, r *http.Request) {
		if media(r.Header.Get("Content-Type")) != "application/json" || r.Header.Get("X-BVD-Check") != "1" {
			http.Error(w, "Use the local website form.", http.StatusForbidden)
			return
		}
		var input struct {
			URL string `json:"url"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "Enter one URL.", 400)
			return
		}
		raw := strings.TrimSpace(input.URL)
		demo := r.URL.Path == "/api/demo"
		request := get
		if demo {
			raw = demoSite
			request = demoResponse
		}
		if !strings.Contains(raw, "://") {
			raw = "https://" + raw
		}
		u, err := validate(raw, nil)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		select {
		case slots <- struct{}{}:
		default:
			http.Error(w, "A check is already running. Try again shortly.", 429)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), scanLimit)
		defer cancel()
		// Reserve a small part of the hard deadline to summarize partial
		// results if a slow server uses all the available network time.
		deadline, _ := ctx.Deadline()
		work, stop := context.WithDeadline(ctx, deadline.Add(-250*time.Millisecond))
		defer stop()
		done := make(chan report, 1)
		go func() {
			defer func() { <-slots }()
			done <- scan(work, u, request, demo)
		}()
		select {
		case result := <-done:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(result)
		case <-ctx.Done():
			http.Error(w, "The 30-second scan limit was reached. Remaining checks were not assessed.", 504)
		}
	}
	mux.HandleFunc("POST /api/scan", api)
	mux.HandleFunc("POST /api/demo", api)
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'; object-src 'none'")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, "Local access only.", 403)
			return
		}
		protected.ServeHTTP(w, r)
	})
}

func main() {
	srv := http.Server{Addr: "127.0.0.1:4173", Handler: app(realNetwork().get), ReadTimeout: 5 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	fmt.Printf("BVD Agent Readiness · http://%s\n", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

// The isolated example uses the same parsers, budgets and draft generator.
// Only the demo endpoint can select this in-memory response function.
const demoSite = "https://linden-cycles.example/"

func demoResponse(_ context.Context, u *url.URL) (*http.Response, error) {
	code := 200
	mime := "text/plain"
	var body string
	switch u.Path {
	case "/":
		mime = "text/html"
		body = `<!doctype html><html lang="en"><head>
    <title>Linden Cycle Works</title>
    <meta name="description" content="Bicycle repairs and custom wheel building for everyday riders.">
    <script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"LocalBusiness","name":"Linden Cycle Works"},{"@type":"Service","name":"Wheel building"}]}</script>
    </head><body><h1>Bike repairs and wheel building</h1>
    <a href="/workshop">Workshop services</a><a href="/wheels">Custom wheels</a><a href="/contact">Contact the workshop</a></body></html>`
	case "/robots.txt":
		body = "User-agent: *\nDisallow: /staff/\nSitemap: " + demoSite + "sitemap.xml\n"
	case "/sitemap.xml":
		mime = "application/xml"
		body = `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>` + demoSite + `</loc></url><url><loc>` + demoSite + `workshop</loc></url></urlset>`
	default:
		code = 404
	}
	return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {mime}}, Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(body))}, nil
}
