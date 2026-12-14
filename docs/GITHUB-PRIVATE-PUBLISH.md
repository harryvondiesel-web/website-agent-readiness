# Private GitHub publication record

**PASS — private repository published and verified.** Preparation and publication were completed on 14 December 2026. GitHub's authenticated API and Git's remote ref confirmed the uploaded project commit.

Repository: [harryvondiesel-web/website-agent-readiness](https://github.com/harryvondiesel-web/website-agent-readiness). **Confirmed visibility: private.** Repository creation and a normal branch push were authorized; no public release or deployment occurred.

## Repository and identity

- The GitHub CLI's authenticated API returned login `harryvondiesel-web`. Browser login was not used as evidence of CLI authentication.
- The local branch initially was `main` with no commits, no staged files and no remotes. The preferred repository name returned HTTP 404 through the authenticated CLI. A new private repository was then created; no unrelated repository was reused.
- Git also contained local tool checkpoint tree references. Initially there were no commit objects or commit history. All 234 pre-existing blob objects, including checkpoint and dangling content, were extracted for secret scanning without changing or deleting Git objects. Only the new `main` branch was pushed; no mirror, force push or checkpoint references.
- Commit attribution used the verified account's public GitHub noreply address, avoiding a local machine email address.

## Intended upload and exclusions

The upload contains only explicitly staged application source, Go module files, offline tests, required web assets, the existing LICENSE and third-party notices, README, this publication record, a portable verification summary and the two documentation images.

Preserved locally and excluded by `.gitignore`:

- Credentials, `.env` variants, key/certificate files and local tool directories.
- Logs, build outputs, test binaries and installed Node dependencies.
- Historical machine-specific `docs/V1-*.md` working notes and `design-qa.md`.
- `docs/ui/` and `docs/provenance/`, including live-site screenshots, saved scan responses and generated customer draft files.
- Optional local live/capture reproduction scripts `testdata/bvd.cjs` and `testdata/provenance-capture.cjs`, which depend on excluded working evidence. The uploaded offline browser suite remains self-contained.

No excluded work was deleted or rewritten. The [portable verification summary](VERIFICATION.md) retains the relevant findings and limitations without private artifacts or machine-specific paths. The index is populated from an explicit file manifest; no blanket add or forced inclusion of ignored files is used.

## Secret and private-data review

Gitleaks 8.30.1, with its built-in rules and full redaction, found zero leaks in the working directory, zero leaks in all pre-existing Git blob objects and zero leaks in the staged upload snapshot. A separate scan of the committed `main` history also found zero leaks before the push. No secret values were printed. The staged content was also checked for private-key markers and machine-specific paths. Secret scanning is evidence of the checks performed, not a guarantee against every possible secret format.

The reviewed upload excludes local paths, command logs, raw scan data and customer files. The attached JPEG is a UI screenshot with no EXIF/profile metadata reported by the file inspection. Public license attributions and synthetic test strings are retained. The existing Git data is preserved; no history rewriting is needed.

## Documentation, images and license

- The README now uses repository-relative links and portable clone/run/build/test commands. It explains the local server requirement, Go and optional browser-test prerequisites, demo versus live behavior, owner-reviewed downloads and bounded scanner limitations.
- `llms.txt` is optional. The checker does not guarantee AI visibility, indexing, citations or recommendations.
- Post-fix Cleirbaut verification reused captured live data. The original visibly incorrect banner was not reproduced; hidden static demo text available to DOM extraction was the confirmed defect. A fresh post-fix public fetch is not claimed.
- The main README image is the unmodified owner-supplied screenshot at `docs/assets/readme-screenshot.jpg` (1056 × 837), with descriptive alt text. Its SHA-256 is `56eeda14ce0968a12b67394f2f26f74f1ad9019aa5e9f32dceed9f78677bbeb2`.
- `docs/assets/social-preview.png` is a separate **1280 × 640** card focused on the headline and illustration. It was rendered from the existing native SVG artwork and Inter font with preserved proportions; the full screenshot was not stretched. **The GitHub social-preview setting has not been configured.** The PNG is ready for that optional setting.
- The existing LICENSE is the complete MIT text with BVD AI Core's 2026 copyright notice. It was inspected and preserved unchanged. Font, icon, mark and Go dependency notices remain included. No new license was selected.
- Application code, interface styles, source artwork, tests and module dependencies are unchanged during packaging. Changes are confined to Git packaging, documentation and documentation assets.

## Checks

The existing dependency was verified; no dependency was installed or added. All preparation checks passed:

```sh
go mod verify
go test -count=1 -cover ./...
go test -race -count=1 ./...
go vet ./...
go build .
node --check web/app.js
node --check testdata/browser.cjs
node --check testdata/visual.cjs
gofmt -l *.go
```

The 25 Go tests passed with 93.9% statement coverage. Race, vet, build and syntax checks passed; formatting listed no files. The build output was kept outside the upload.

The existing optional browser suite also passed using the already installed Playwright and sandboxed Chrome, with its documented `go test -tags browser -run '^TestBrowser$' -count=1 -v .` invocation. It used controlled offline scan responses. It verified theme/source switching, safe rendering, navigation, both actual downloaded files versus previews, entities and Hungarian accents. Go and browser checks also passed from the separate staged upload snapshot, confirming that excluded local files are not required. No public-site scan was needed for packaging.

The reviewed snapshot contains exactly the 31 files in the explicit upload manifest (under 1 MB). All 13 repository-relative Markdown links resolve to uploaded files. Image dimensions, excluded-file absence, secret checks and unchanged product hashes passed. The snapshot contains no local scan artifacts or machine-specific paths.

## Independent review and publication

Separate read-only final upload review: **APPROVE — no material objections to the 31-file staged upload.** The reviewer independently checked the exact index manifest and relative links, exclusions, unchanged product hashes, all three zero-finding secret reports, MIT/notices, screenshot hash/metadata, readable 1280 × 640 social asset, documentation accuracy and test results. The reviewer reran the Go suite (PASS, 93.9% coverage) and reviewed both passing offline browser logs. The approval was obtained before committing or pushing the project.

Repository creation: **PASS**, using the authenticated CLI with explicit private visibility. The connector does not expose repository creation or Git push, so those operations used the CLI. The new `origin` points to the repository above. Authenticated GitHub metadata confirmed owner `harryvondiesel-web`, `private:true`, visibility `private` and default branch `main` before and after the normal push.

Project upload: **PASS**. The first reviewed project commit was `a58f2e871ceaa3bf9627e48d01b93e16151b350e`. After pushing only `main`, the local HEAD, GitHub's `heads/main` API and Git's remote `refs/heads/main` all matched that commit. The recursive remote tree was checked against the exact 31-file manifest, and every uploaded file's Git blob hash matched the reviewed local commit. The remote has only the intended `main` branch.

This documentation-only follow-up records those verified observations. The same read-only reviewer approved this publication-result update before its normal follow-up push; no product or asset files changed. The reviewer independently queried GitHub and confirmed owner, private visibility, default branch and the matching uploaded project commit.

## Known limitations and unfinished items

- Secret scanning and manual review cover the uploaded content and existing Git blobs; they cannot prove the absence of every conceivable sensitive string.
- Historical scan artifacts remain local. The uploaded verification summary identifies captured/replayed evidence and untested cases without claiming a fresh post-fix Cleirbaut scan.
- Browser checks used installed Chrome and simulated viewport sizes; other browsers, physical devices, screen readers and business accuracy remain outside that evidence.
- The social-preview file is prepared but not configured in GitHub settings. No deployment, public visibility change, live website edit or GitHub release is part of this work.
