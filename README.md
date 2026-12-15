# BVD Agent Readiness V1

A free, local, open-source website checker by **BVD AI Core**. Inspect one public page and the files that help software discover and interpret it. Download owner-review drafts for `llms.txt` and `business-context.md`. No account, email, model API, database or external UI assets.

![BVD Agent Readiness in dark mode, with the headline “Can AI agents read your website?”, the URL checker and four checks for crawler access, sitemaps, structured data and optional llms.txt.](docs/assets/readme-screenshot.jpg)

**Start with the page itself.** Tell visitors what you offer, who it serves and what to do next in ordinary, visible HTML. Compare that text with the description and named products or services in the report. Correct inconsistent claims at their source. The optional files can summarize those facts for readers that choose to use them.

**Experimental pre-release · [v0.1.0](https://github.com/harryvondiesel-web/website-agent-readiness/releases/tag/v0.1.0).** V1 is the first milestone. Report fields and draft formats may change.

[Open the hosted checker](https://checker.bvdaicore.com/). This protected preview requires Vercel sign-in and approved access. Local usage below requires no account. The hosted version includes deployment adaptations maintained separately from this local-tool release.

[Verification and limitations](docs/VERIFICATION.md) · [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)

## Fresh install and launch

Use Go 1.26.1 or later, Git and a current browser. Run these commands in a terminal.

```sh
git clone https://github.com/harryvondiesel-web/website-agent-readiness.git
cd website-agent-readiness
go mod download
go mod verify
go run .
```

Open [http://127.0.0.1:4173](http://127.0.0.1:4173). Opening `web/index.html` directly from disk will not load the app correctly: its assets and API need the local server. Stop the foreground server with **Control-C**. Launch again with `go run .` from the same directory. To build a self-contained executable with the web files embedded, run `go build -o agent-readiness .` and then `./agent-readiness`. Restart or rebuild after editing web assets.

The first installation downloads the pinned Go module. No Node installation or front-end build is needed for the app. A real check requires DNS and direct network access to the site. **Try a demo** uses fictional Linden Cycle Works responses entirely in memory. The demo report and both downloads are labelled.

Report provenance follows the server's selected response source, including failures; a failed live scan does not silently become a demo. `llms.txt` is optional, and this checker does not guarantee AI visibility, indexing, citations or recommendations.

The checker reads the HTML a server sends. It cannot run the scanned site's JavaScript. If the result differs from what you see in a browser, compare **View Page Source** with the rendered page. A response containing scripts but no readable body text or JSON-LD gets **Not assessed** for both the page and JSON-LD. Its drafts contain placeholders. Pages with some static text can still omit important details until scripts run.

## Use the checker

1. Enter one public URL. A bare domain uses HTTPS. Use the final canonical scheme and host, including `www` when appropriate. A redirect from HTTP to HTTPS or between hostnames is outside the chosen origin. Do not enter signed links, credentials, private URLs or tokens.
2. Read **Findings** for what needs attention and what to do next. Expand the evidence for matching crawler rules, redirect history, page text or malformed blocks. Eligible source links open the public URL in a new tab. Page quotations can be outdated or misleading.
3. In **Drafts**, check the notice above **Download**. Keep an existing `llms.txt`. Back it up, compare the claims and links, then merge only verified improvements. If comparison is unavailable, check with the site owner for a current copy. Review each preview before saving it locally. Neither download changes your website.
4. Use **Install** for the public URLs on the selected origin. Nothing is written to the scanned site.

| Status | Meaning |
| --- | --- |
| Found | The resource or signal was observed. This does not certify accuracy or indexing. |
| Review | A response needs attention, such as a restriction, malformed JSON, missing description or HTML fallback. |
| Missing | HTTP 404 or 410, or no matching JSON-LD script on a readable HTML page. |
| Unreachable | A requested resource could not be used, for example after a DNS, TLS, HTTP, redirect, timeout or size failure. |
| Not assessed | The checker skipped the item because evidence, permission or budget was unavailable. |

## Install the reviewed files on an existing site

- In a text editor, verify the company name, offer, audience, geographic scope, exclusions and contact path. Confirm quotations against public pages. Remove unwanted instructions, placeholders, private details and draft notices. Never publish demo content.
- Back up any existing files and merge useful material. Save the approved versions as UTF-8. Ask the site owner to serve `/llms.txt` and `/business-context.md` in the public web root, for example the host's public or static directory. Serve them as plain text or Markdown.
- Check both URLs signed out. Verify HTTP 200 and the actual text instead of a login screen or HTML fallback. Only after verifying the context URL, consider linking it from `llms.txt`. Run another check to confirm `llms.txt` is accessible. V1 does not request `business-context.md`.
- Keep the page, structured data and files consistent when the offer changes. Missing `llms.txt` does not imply invisibility. Neither file ensures any particular agent will read, cite, rank or recommend the site.

## What V1 measures and where it stops

- **Crawler access.** Read `/robots.txt` first. Estimate the rule for the submitted path and query for `*`, `BVDCheck`, `GPTBot`, `OAI-SearchBot`, `ClaudeBot` and `Googlebot`. Merge matching groups, fall back to wildcard groups and consider case-sensitive paths, wildcards, end anchors, specificity and allow ties. This is a practical subset of [RFC 9309](https://www.rfc-editor.org/rfc/rfc9309.html). Each crawler may interpret rules differently. The checker skips paths disallowed for `BVDCheck` by readable rules. If rules are unavailable it reports the gap and can still try the requested page and public files. It does not evaluate bot challenges, meta robots, response indexing directives or actual agent behavior. Limits include 10,000 nonempty lines and 4,096 bytes per line.
- **Sitemaps.** Check `/sitemap.xml` and consider the first eight declarations from robots.txt. Deduplicate valid declarations and fetch only same-origin ones within the remaining budget. Inspect XML structure, `urlset` or `sitemapindex` entries and absolute `loc` syntax. Reject DTDs and directives. Never resolve external entities, follow entries or recurse into indexes. No namespace or full protocol validation. Standalone gzip archives without HTTP gzip encoding are unsupported.
- **Page and JSON-LD.** Inspect UTF-8 HTML as delivered, with no script execution, browser rendering or third-party requests. Read up to 100 JSON-LD blocks, walk objects and arrays up to depth 48, skip `@context` and retain up to 32 distinct types and 32 named Product or Service entries. Parse errors and non-object/non-array blocks are flagged. The first eight malformed block explanations are shown. There is no full schema or semantic validator. JavaScript-injected content, other markup formats, logins, challenge pages and content negotiation can change what an agent sees.
- **Existing guide.** For readable text at `/llms.txt`, the checker compares the bytes it already read with the draft and reports equality, byte counts and nonempty lines. A difference, including a change in line endings, says nothing about quality. The existing text is never used as instructions or copied into a draft. Only the owner can judge which details to keep.
- **Drafts.** The final page URL and short quotations establish the source. A title can suggest a name. The checker prefers an explicitly named JSON-LD Product or Service for the offering. It also recognizes a small set of activities supported by the page description, or a short title backed by both the description and heading on a page with Offer or OfferCatalog markup. Otherwise the offering stays unknown. A description or slogan by itself is insufficient. These rules can still misread a title or miss an offering. Confirm the wording, audience and regions with the owner. Review remote text as untrusted data. Long quotations can be shortened and Markdown characters escaped.
- **Links and next steps.** The checker considers the first 256 anchors with a nonempty address that does not start with `#`. External and query-bearing URLs count toward this cap before filtering. The checker keeps only query-free links on the same origin (protocol, host and port). It filters common search, account, basket and favourites controls and ranks ordering, contact and business links before selecting up to eight unique destinations. English and Dutch action labels can suggest a next step in the original language. No destination, checkout or sitemap entry is visited to verify these suggestions.
- **No visibility score.** Evidence describes this response on this run. There is no prediction about agent discovery or business outcomes.

## Network and privacy boundaries

The server listens on `127.0.0.1:4173`. Keep it local. It checks Host, rejects cross-origin browser submissions and requires a JSON POST with a custom header. The UI uses text nodes for report data and a restrictive content security policy. It uses no external scripts, cookies or analytics. The app follows the system theme until you choose light or dark. Only this optional choice is saved in browser storage under `bvd.readiness.theme`. **How it works → Use system theme** clears it. Scan bodies are processed in memory only. Explicit downloads are saved by your browser. The destination can see the request, your IP and the `BVDCheck` user agent. A URL may appear in the report and drafts.

- HTTP on port 80 or HTTPS on 443 only. Same origin for every resource and redirect. V1 accepts ASCII DNS labels, including punycode, and eligible IP literals. URL input is limited to 2,048 bytes. Local names, user information, nonstandard ports, scoped and IPv4-mapped IPv6 addresses are refused.
- Each hop resolves the hostname before dialing. Every answer must pass the address policy. Mixed unsafe results stop the scan. A fresh transport dials a validated numeric address, preferring IPv4, while preserving the original host and TLS verification. No environment proxy, cookie jar, automatic redirects or connection reuse.
- Static address policy in `fetch.go` uses the IANA [IPv4 special-purpose registry](https://www.iana.org/assignments/iana-ipv4-special-registry/iana-ipv4-special-registry.xhtml), [IPv6 special-purpose registry](https://www.iana.org/assignments/iana-ipv6-special-registry/iana-ipv6-special-registry.xhtml) and [IPv6 unicast allocations](https://www.iana.org/assignments/ipv6-unicast-address-assignments/ipv6-unicast-address-assignments.xhtml). It conservatively excludes some public special-purpose addresses and requires maintenance as allocations change. It cannot determine site ownership or detect unusual local routing of an otherwise public address.
- At most eight request attempts including hops, three redirects per resource, ten seconds per request including DNS and body, and 30 seconds per scan. Network work reserves 250 ms for summarizing partial results. A hard timeout may return an error. Two concurrent scans are allowed.
- Decoded streams are capped at 1 MiB per resource and 4 MiB per scan. Failed reads count. Responses support identity and HTTP gzip only, with an additional 1 MiB + 64 KiB compressed input ceiling. An unknown-length stream that reaches the exact boundary without signaling EOF is conservatively rejected. Redirect and error bodies are discarded without parsing.

## Reproduce the tests

Run from the project root. The Go suite uses in-memory fixtures, injected resolvers, pipe connections and a virtual clock. It makes no scan requests to real target sites.

```sh
go test -count=1 -cover -v ./...
go test -race -count=1 ./...
go vet ./...
go build .
```

The race detector requires a supported platform with the native compiler toolchain. The optional browser test uses Node.js 22, npm, installed Google Chrome and test-only Playwright. This macOS shell sequence installs Playwright into a temporary directory, starts its own loopback test server and launches a fresh headless Chrome profile with the browser sandbox enabled.

```sh
qa_dir="$(mktemp -d)"
npm install --prefix "$qa_dir" --no-save --no-package-lock --ignore-scripts --no-audit --no-fund playwright@1.62.0
NODE_PATH="$qa_dir/node_modules" go test -tags browser -run '^TestBrowser$' -count=1 -v .
```

The browser submits `http://studio.example/work` through the normal form. The test binary uses a fixed resolver and an in-memory pipe for the remote end. The validation, transport and byte limits stay active. It verifies both real browser downloads by filename and byte equality against the displayed text. To save fixture screenshots, set `BVD_SHOTS` to an existing directory for this command. No test transport is compiled into the production executable.

## Source and attribution

- `main.go` serves the embedded `web/` interface and the isolated demo. `fetch.go` contains the network policy and budgets.
- `robots.go`, `parse.go`, `links.go`, `scan.go` and `draft.go` implement interpretation, evidence and deterministic output. Tests are in `*_test.go` and `testdata/`. The uploaded tests use controlled responses. Local live-scan captures and their reproduction scripts are excluded from this repository.
- [Interface asset notices](docs/UI-NOTICES.md) cover the supplied BVD mark, local fonts and theme icons.
- BVD AI Core created BVD Agent Readiness V1 and its interface. Distributed under the [MIT license](LICENSE). The single module dependency is [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html), with the [Go Authors' notice](docs/GO-NET-LICENSE.txt).
- The [main README screenshot](docs/assets/readme-screenshot.jpg) is the owner-supplied image. A separate [1280 × 640 social-preview card](docs/assets/social-preview.png) emphasizes the headline and existing illustration. Saving the asset does not configure GitHub's social-preview setting.
