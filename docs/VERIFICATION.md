# Verification and limitations

This portable summary describes local verification of BVD Agent Readiness V1 on 14 December 2026. Historical counts below apply to the build identified here, not to every website. Detailed local working notes, scan captures, customer draft files and screenshots of scanned sites are intentionally excluded from the repository.

## Checked behavior

- The Go suite has 25 tests and 93.9% statement coverage. It covers public-address validation, DNS pinning, redirects, TLS verification, request/byte/time limits, robots rules, sitemap parsing, JSON-LD, draft generation, source isolation and existing-file comparison. These tests use injected responses and make no public-site scan requests.
- The optional browser suite uses the normal local form with a controlled transport. It exercises fictional demo → normal English fixture → normal Dutch fixture → demo. It checks both themes, keyboard focus, navigation, source notices, safe rendering and layout at 1440, 390 and 320 CSS pixels, plus additional homepage widths.
- Both actual browser downloads are read from disk and compared with the preview's UTF-8 bytes. The entity/accent fixture includes `Pistolets & stokbrood · Árvíztűrő tükörfúrógép`. Markup-shaped text stays inert. HTML entities decode once; raw JSON-LD text is not globally unescaped.
- Existing-file tests cover equality, differences, unavailable text and HTML fallback. The UI preserves keep, back up, compare and merge guidance. `llms.txt` remains optional. A missing file does not establish that a website is invisible to agents.
- The existing bakery regressions check supported offerings and explicit unknowns, useful-link ranking, Dutch ordering labels, practical owner advice and precise JSON-LD scope/status. Suggested action destinations and checkout remain untested.

## Provenance follow-up

A bounded production scan of Cleirbaut returned `demo:false` through the normal scan endpoint. The handler's production entry point uses the real network exchange; only the separate demo endpoint selects fictional responses. Status codes, URLs and request counts were not treated as sufficient proof of fetching by themselves.

The originally reported **visibly** wrong demo banner was not reproduced. The confirmed defect was static fictional text remaining in the DOM while the paragraph was hidden (`display:none`, zero layout rectangles). Visible page text excluded that warning; raw DOM text included it. No mixed fixture/live findings or silent fixture fallback was found.

The fix creates the provenance notice from the report's actual source flag and clears it on reset. Fictional demo notices remain explicit in the report and both downloads. Draft text no longer re-encodes already-decoded ampersands; angle-bracket, Markdown and URL protections remain.

**Post-fix Cleirbaut verification reused captured live data.** The updated local UI was tested with that saved response, the real isolated demo endpoint, both themes, switching and actual downloaded files. Those were capture replays, not fresh public scans. The original extension's extraction method, original visible-banner observation and a fresh post-fix public fetch remain unverified. Separate read-only reviews approved the scoped fix before implementation and the final evidence afterward.

## Reproduce the repository checks

See the [README test commands](../README.md#reproduce-the-tests). Go, race, vet, build, JavaScript syntax, formatting and the optional offline browser suite were rerun for private-repository preparation. The [publication record](GITHUB-PRIVATE-PUBLISH.md) records the current packaging results. No public-site retest, dependency installation or product code change was required for packaging.

## Known limits

The checker inspects one UTF-8 HTML response and bounded public discovery files. It does not execute page scripts, visit sitemap destinations, perform a complete schema validation, verify business claims, exercise checkout, assess actual agent behavior or promise AI visibility. Owner review remains necessary before installing either draft. The static public-address policy needs maintenance as address allocations change.

Browser verification used installed Chrome on macOS with simulated viewport sizes. Safari, Firefox, physical devices, screen readers and other operating systems were not exercised. A measured contrast sample is not a full accessibility certification. Local scan/customer artifacts and their optional live-retest scripts remain excluded; the uploaded offline suite is self-contained with the documented optional test tools.
