# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make build      # Run templ generate + go build (outputs binary at ./main)
make run        # Run the application (go run cmd/api/main.go)
make test       # Run all tests with verbose output (go test ./... -v)
make watch      # Live reload with air
make coverage   # Coverage report excluding generated _templ.go files
make clean      # Remove binary and tmp files
make shots      # Screenshot each page at phone, desktop and ultra-wide, light and dark, into shots/
```

Run a single test:

```bash
go test ./cmd/web/ -run TestNotesPageHandler -v
```

**Important**: `templ generate` must be run before building or testing when `.templ` files have changed. `make build` handles this automatically; running `go test` or `go build` directly will use stale generated files.

## Architecture

This is a technical journal and content management system built with Go, Templ, and HTMX.

### Request Flow

```
cmd/api/main.go → internal/server/server.go (NewServer)
                → internal/server/routes.go (RegisterRoutes)
                → cmd/web/*.go (handlers)
                → internal/storage/ (S3)
```

### Key Packages

- **`cmd/web/`** — HTTP handlers and Templ templates. Each content type has a `*.go` (handler logic), `*.templ` (template source), and generated `*_templ.go`. **Never edit `_templ.go` files directly.**
- **`internal/server/`** — HTTP server setup and route registration. Routes pass `storage.Storage` and `auth.Auth` into handlers. `RegisterRoutes` calls one `register*Routes` function per area (home, sections, admin, auth, site) on the standard library mux. Every pattern names its method (`GET /notes/{slug}`, `POST /admin/sections`), so handlers don't check it. Any other path or method gets the not-found page.
- **`internal/storage/`** — S3 storage. Each document is a `.yaml` metadata file plus a `.md` body, converted to HTML at read time.
- **`internal/model/`** — Shared `Document` struct (`title`, `subtitle`, `body`, `tags`) embedded by all content types via `yaml:",inline"`.
- **`internal/auth/`** — Cookie-based sessions (gorilla/sessions). Sign-in is Google via an Amazon Cognito user pool; `oidc.go` performs the handshake and admits only members of the pool's `admins` group. There is no user database.

### Content Types

Four content types all embed `model.Document`: `Note` (has `date`, whose year groups the Notes page, optional `updated`, and optional `project`, the slug of the project it came from), `Project` (has optional `startDate` and `endDate` as `2025-01`; listed by newest start, then title, with undated ones last), `ReadingList` (has `author`, `link`), `Letter`. Each is stored as a `.yaml` + `.md` pair under `{notes,projects,reading-list,letters}/` in the S3 bucket.

Each document's URL is its filename slug under its type, e.g. `/notes/building-timterests-2026-03-01`, from `Document.Slug()`. A new document's file is named from its title (and date, for notes) once, when it is created; editing always saves to the same file, so its URL never changes. `list` is reserved for the list fragment, so saving and upload reject it (`model.ValidateSlug`). The list position (`Document.ID`) shifts as documents are added, so never put it in a link.

### HTMX Pattern

One URL, one response. Handlers never branch on `HX-Request`, because CloudFront ignores `Vary` and would serve one variant for the other. The one exception is `requireAuth`, whose responses are never stored: a signed-out htmx request gets `HX-Redirect` to the login page.

- **Navigation:** page-to-page links use `hx-boost` against the real full-page URLs (cards, nav and footer), so a click and a deep link get the same page. Forms are not boosted. Sign-out is a `POST /logout` so no outside link can sign an admin out.
- **POST bodies:** CloudFront signs requests to the function URL, so every POST must carry `x-amz-content-sha256`, the hex SHA-256 of its body. `assets/js/signed-requests.js` adds it to every htmx request. A plain HTML POST form can't send the header, so every POST goes through htmx (`hx-post`). Handlers that end on another page reply with `web.RedirectPage`, which sends `HX-Redirect`. Read-only forms such as Download use GET.
- **In-page updates:** each gets its own fragment route, and `hx-get` points at it: `/projects/list`, `/reading-list/list`, `/letters/list` and `/admin/documents/table`. Notes have none: their filter dropdown and tags load the full page at `/notes?tag=&project=`.
- **Public pages:** render the same for everyone. Admin controls live under `/admin/*`, and the nav shows admin links on admin pages only.

### Editing in Place

Every note, project, book and letter page has an Edit button, which swaps the page's content for a form (`cmd/web/edit.templ`).

- **The button:** it is in the page for everyone but starts `hidden`, because public pages are cached and must be the same for all. Signing in sets a `signed_in` cookie next to the session cookie; `assets/js/edit.js` reads it and shows the button. The cookie grants nothing: every `/admin/*` route checks the signed session.
- **Routes:** `GET /admin/documents/edit?key=` returns the form, `POST /admin/documents/edit` saves it, and `GET /admin/documents/view?key=` returns the document's page for Cancel. None are stored, so the admin sees a save at once; the public page can lag by the edge's cache time.
- **Saving** (`cmd/web/save.go`): an edit goes back to the same file, whatever the title or date becomes. Text is saved exactly as typed, since raw HTML is dropped when the Markdown is rendered. Fields the form doesn't show are kept.

### New Documents and Drafts

Each list page has a New button, hidden and revealed the same way as Edit, that opens the same form empty (`GET /admin/documents/new?type=`).

- **Drafts:** a document with `draft: true` in its YAML is unpublished. The service lists leave drafts out, so every page, the feed and the sitemap do too; read documents through them. `service.WithDrafts` lets them through, for an admin only. A draft's own page is a 404 for a visitor.
- **Hiding:** a published document's editor has a Hide button, which saves it as a draft at the same address. Publish brings it back. Visitors can see a cached copy for about a minute after hiding.
- **In one place:** the Documents page marks drafts, shows tags and filters by either, and the Drafts card on `/admin` opens it at `/admin/documents?show=drafts`.
- **On the list:** an admin sees drafts among the published documents, marked and fainter, with a Show filter for all, published or drafts. `?show=` on a list needs sign-in and is never stored. The public list is cached and the same for everyone, so a script swaps in `?show=all` for a signed-in admin.
- **Saving:** a draft needs only a title. Save draft is the form's first submit button, so pressing Enter never publishes. A new document whose filename is taken is refused with a warning and nothing is saved. Publishing keeps the filename.

### View as Visitor

The header has a switch, revealed the same way as Edit, that shows an admin the site as a visitor gets it. It sets the `view_as_visitor` cookie, which makes `auth.IsAuthenticated` answer no, so pages, drafts, hidden sections and admin routes all behave as if signed out. Always decide who is signed in through `IsAuthenticated` or `auth.IsAdmin`, or a page will differ between the two. Signing in or out turns it off.

### Analytics

Google Analytics runs only when `GA_MEASUREMENT_ID` is set, and only for a visitor who said yes to the cookie banner; until then nothing is loaded from Google. The banner is in every page but starts `hidden`, for the same caching reason as Edit, and `assets/js/analytics.js` reveals it. The answer is kept in the `analytics_consent` cookie, and the footer's Cookies button asks again. A signed-in admin is never asked or counted.

Google counts the first page when its script loads; `analytics.js` counts the ones htmx opens after that, once the title is updated, so "Page changes based on browser history events" must be off in the property's enhanced measurement settings, or boosted links count twice.

### Section Visibility

Each section (notes, projects, reading-list, letters) is `public` or `admin`, set in `settings/sections.yaml` in the bucket (`internal/sections`); `storage/testdata/settings/sections.yaml` is a sample. Only a section set to `public` is public: one left out of the file, or a missing or unreadable file, means admin-only. Home is not a section and is always public. Every server caches the file for 30 minutes. Toggle sections from the Sections form on `/admin` (`POST /admin/sections`). Saving updates that server at once; other servers pick it up within 30 minutes.

Routes go through `s.section(name, ...)`. An admin section returns 404 to everyone but an admin and is always `no-store`, so the edge never caches one response for the other. RSS follows notes.

A hidden section drops out of the nav, home cards and sitemap, and with no section public the nav bars are left out. Templates read the settings with `sections.FromContext(ctx)`, so a page depends on the settings, never on who is viewing. Letters work the same way: make them public and their pages render for everyone.

### Storage

All content goes through the S3 client. Documents are streamed from the bucket into memory, and writes and deletes go straight to the bucket. An S3 failure returns an error page; there is no fallback. Only `images/` is served publicly, at `/storage/images/...`; every other prefix (letters, prompts, documents, settings) is private.

Set `LOCAL_STORAGE_DIR` to work from files instead: `NewStorage` then starts an in-process S3 stub (`internal/storage/local.go`) on a loopback port that reads and writes under that directory, so nothing else in the app changes. Tests use the same stub through `internal/storage/storagetest`. `storage/testdata/` holds the shared fixtures.

### Required Environment Variables

| Variable                         | Purpose                                                                          |
| -------------------------------- | -------------------------------------------------------------------------------- |
| `PORT`                           | HTTP server port                                                                 |
| `SESSION_NAME`                   | Session cookie name (public identifier, not a secret)                            |
| `SESSION_KEY`                    | Secret signing the session cookie; min 32 chars, server refuses to start if short |
| `AWS_BUCKET_NAME`                | S3 content bucket (required unless `LOCAL_STORAGE_DIR` is set)                   |
| `AWS_REGION`                     | Bucket's AWS region (required unless `LOCAL_STORAGE_DIR` is set)                 |
| `LOCAL_STORAGE_DIR`              | Serve and save content as files under this directory instead of S3; local only   |
| `GA_MEASUREMENT_ID`              | Google Analytics ID (`G-...`); omit to turn off analytics and the cookie banner  |
| `SITE_URL`                       | Base URL for SEO (canonical, sitemap, OG tags) and the OAuth callback            |
| `COGNITO_DOMAIN`                 | Cognito hosted domain; used for the logout endpoint                              |
| `COGNITO_USER_POOL_ID`           | Cognito user pool ID; the OIDC issuer is derived from it                         |
| `COGNITO_CLIENT_ID`              | Cognito app client ID                                                            |
| `COGNITO_CLIENT_SECRET`          | Cognito app client secret                                                        |
| _(access control)_               | Membership of the `admins` group in the user pool, managed in the AWS console    |
| `SITE_NAME`                      | Site name shown in titles, banner, JSON-LD (default: `Timterests`)               |
| `SITE_SUBTITLE`                  | Banner subtitle (default: `Tim's interests`)                                     |
| `AUTHOR_NAME`                    | Author name for footer, JSON-LD, descriptions (default: `Tim Scott`)             |
| `SITE_DESCRIPTION`               | Fallback meta description                                                        |
| `REPO_URL`                       | GitHub repo URL for footer link                                                  |
| `PORTFOLIO_URL`                  | Portfolio URL linked from the footer and the home intro                          |
| `FONTAWESOME_KIT_ID`             | FontAwesome kit ID; omit to use the built-in kit                                 |
| `SSL_CERT_FILE` / `SSL_KEY_FILE` | Optional TLS; server falls back to HTTP if absent                                |
| `ORIGIN_SECRET`                  | CloudFront's `X-Origin-Secret` value; others get 403. Omit locally               |
| `SSM_PARAMETER_PATH`             | Loads every SSM param under this path into the env at startup. Omit locally      |

Load via `.env` file — `godotenv/autoload` is imported in `internal/server/server.go`. See `.env.example` for all available variables.
