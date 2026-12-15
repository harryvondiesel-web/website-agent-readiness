# Verification and limitations

Detailed local working notes, scan captures, customer draft files and screenshots of scanned sites are intentionally excluded from the repository.

## Experimental v0.1.0 candidate · 15 December 2026

The documented clone, module download, verification and build succeeded with Go 1.26.1 and empty caches. The staged source passed 27 Go tests with 94.2% statement coverage, race detection, vet, build, JavaScript syntax checks and the offline Chrome suite.

Two fresh public scans went through the production form with the fictional demo between them. The first site had an existing guide and the second returned HTTP 404 for that optional file. Both website reports used the live route. The demo used the isolated route. For all three reports, the two downloaded files matched their respective API strings and previews byte for byte. The fresh second scan supplements the earlier Cleirbaut replay described below.

Controlled tests cover two launch fixes. An empty script-driven page leaves the page and JSON-LD unassessed and produces placeholder drafts. Static text and JSON-LD blocks, including malformed blocks, remain inspectable. A robots rule can now prevent a request for a query-bearing sitemap address on the robots path. No access restriction was tested against a public target.

## Earlier verification · 14 December 2026

### Checked behavior

- The Go suite has 25 tests and 93.9% statement coverage. It covers public-address validation, DNS pinning, redirects, TLS verification, request/byte/time limits, robots rules, sitemap parsing, JSON-LD, draft generation, source isolation and existing-file comparison. These tests use injected responses and make no public-site scan requests.
- The optional browser suite uses the normal local form with a controlled transport. It exercises fictional demo → normal English fixture → normal Dutch fixture → demo. It checks both themes, keyboard focus, navigation, source notices, safe rendering and layout at 1440, 390 and 320 CSS pixels, plus additional homepage widths.
- Both actual browser downloads are read from disk and compared with the preview's UTF-8 bytes. The entity/accent fixture includes `Pistolets & stokbrood · Árvíztűrő tükörfúrógép`. Markup-shaped text stays inert. HTML entities decode once; raw JSON-LD text is not globally unescaped.
- Existing-file tests cover equality, differences, unavailable text and HTML fallback. The UI preserves keep, back up, compare and merge guidance. `llms.txt` remains optional. A missing file does not establish that a website is invisible to agents.
- The existing bakery regressions check supported offerings and explicit unknowns, useful-link ranking, Dutch ordering labels, practical owner advice and precise JSON-LD scope/status. Suggested action destinations and checkout remain untested.

### Provenance follow-up

A bounded production scan of Cleirbaut returned `demo:false` through the normal scan endpoint. The handler's production entry point uses the real network exchange; only the separate demo endpoint selects fictional responses. Status codes, URLs and request counts were not treated as sufficient proof of fetching by themselves.

The originally reported **visibly** wrong demo banner was not reproduced. The confirmed defect was static fictional text remaining in the DOM while the paragraph was hidden (`display:none`, zero layout rectangles). Visible page text excluded that warning; raw DOM text included it. No mixed fixture/live findings or silent fixture fallback was found.

The fix creates the provenance notice from the report's actual source flag and clears it on reset. Fictional demo notices remain explicit in the report and both downloads. Draft text no longer re-encodes already-decoded ampersands; angle-bracket, Markdown and URL protections remain.

**The 14 December follow-up reused captured live data.** The updated local UI was tested with that saved response, the real isolated demo endpoint, both themes, switching and actual downloaded files. The original extension's extraction method and original visible-banner observation remain unverified. Separate read-only reviews approved the scoped fix before implementation and the final evidence afterward.

## Reproduce the repository checks

See the [README test commands](../README.md#reproduce-the-tests). The [publication record](GITHUB-PRIVATE-PUBLISH.md) describes the initial private upload on 14 December.

## Known limits

The checker inspects one UTF-8 HTML response and bounded public discovery files. It does not execute page scripts, visit sitemap destinations, perform a complete schema validation, verify business claims, exercise checkout, assess actual agent behavior or promise AI visibility. Owner review remains necessary before installing either draft. The static public-address policy needs maintenance as address allocations change.

Browser verification used installed Chrome on macOS with simulated viewport sizes. Safari, Firefox, physical devices, screen readers and other operating systems were not exercised. A measured contrast sample is not a full accessibility certification. Local scan/customer artifacts and their optional live-retest scripts remain excluded; the uploaded offline suite is self-contained with the documented optional test tools.
