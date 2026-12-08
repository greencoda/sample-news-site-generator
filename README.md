[![Go 1.27][goversion-badge]][goversion-url]
[![Build Status][actions-badge]][actions-url]
[![Go Coverage][gocoverage-badge]][gocoverage-url]

# test-source-service

Generates deterministic fake news websites on the fly, for testing crawlers and
ingestion. No database, no LLM — every byte is a pure function of the URL.

```
GET /florist-news                 → home page of the "Florist News" site
GET /florist-news/world           → a category
GET /florist-news/world/2026-12-03-2-some-headline   → an article
GET /florist-news/contact         → always present; says where the site "publishes from"
```

The **first path segment** (`[a-z0-9_-]`, max 63 chars, case-insensitive) is the site.
The same segment always yields the same site: name, design, language, publishing
location, categories, pages, articles and images.

## What a site has

| Thing | Details |
|---|---|
| Location | 40% US · 35% EU · 10% Australia · 5% India · 5% China · 5% elsewhere (CA, BR, MX, ZA, AE, NZ, SG) |
| Language | English 80% of the time, otherwise the country's main language (de, fr, es, it, nl, pl, sv, pt, zh, hi, ja, ru, ko). English-speaking countries are always English. |
| Design | Hue + secondary hue, saturation, light/dark, warm/cool/neutral tint, fonts, radius, width, density, image ratio; 6 header styles (centered, split, band, masthead, minimal, dark), 4 nav styles, 8 home layouts (hero-grid, list, magazine, cards, mosaic, columns, sidebar, headlines), 3 card styles × 4 image placements, 4 article layouts, 3 footers, heading and quote styles, 3 gallery layouts, optional ticker and drop cap |
| Site kinds | ~68% regular sites with sections; ~18% **single "News" stream** (no sections); ~14% **company "Press releases" site** (no sections, no gallery/advertise pages, always About + Careers). |
| Authors | Each staff member is tied to 1–2 sections (their beat); an article's author is always picked from the people covering its section. Flat sites: whole newsroom (news) or a two-person comms team (press). |
| Sections | 4–7 of: world, local, business, technology, sports, culture, health, science, opinion, lifestyle. About half of the sites are **multi-level**: ~75% of their sections get 2–3 subsections (e.g. world → europe/americas/asia, sports → football/tennis/athletics, business → markets/startups/economy; 3 per section available, localised). Dropdown menus, sub-nav pills and breadcrumbs on those sites. |
| Pages | 3–5 of: about, our-story, gallery, team, advertise, careers, privacy — **plus contact, always** |
| Articles | Per day: 0 to the site's max (1, 2, 3, 5 or 10); some sites skip weekends. History: 4 months back from today. |
| Images | Illustrated scenes drawn with [fogleman/gg](https://github.com/fogleman/gg), matched to the article's section, with 2–4 variants each (32 in total, day or night): world (globe, dotted map with pins), local (skyline, residential street, town hall), business (bars, donut, candlesticks, coin stacks), technology (circuit board, server racks, laptop with code, network graph), sports (pitch, running track, basketball court, trophy), culture (stage, vinyl + equalizer, gallery), health (ECG, pills), science (atom, molecule, DNA, lab glassware), opinion (speech bubbles, quote mark, megaphone), lifestyle (hills, coffee cup, mountain lake with plane); avatars are portraits (hair, glasses, beard vary). `/<site>/_img/{article,gallery,avatar}/<seed>.{png,jpg,svg}` — pages reference png or jpg depending on the site; `.svg` is a light abstract variant. 1200×675, ~35–50 ms to render, cached immutably by clients. |
| URLs | Every site has its own URL scheme (see below) |
| Machine readable | `/<site>/feed.xml` (RSS), `/<site>/sitemap.xml`, `/<site>/robots.txt`, JSON-LD (`NewsArticle`, `NewsMediaOrganization`), OpenGraph |

## Configurator

The homepage (`/`) is a configurator: pick a name and, optionally, the country of origin,
language, date format, publishing frequency and section structure (single "News" stream, company press releases,
multiple sections, nested sections). Anything left on *Auto* is picked by the site as usual.
The page shows a live preview and the resulting URL.

A configuration is just part of the slug, after a double underscore, so every link, feed
and image of the site stays inside it and the result is still a pure function of the URL:

```
/vienna-post__1akb8
```

The suffix is a fixed-width, 5 character base-36 code that packs every option (the order of
each option's values is part of the URL, so new values are only ever appended, and every option has
fixed spare room so appending never changes an existing code). The configurator
and `/_new` produce it. The spelled-out form is still accepted everywhere and means the same
site, e.g. `/vienna-post__cc-de_lang-de_date-ymd_sec-nested`:

| Key | Values |
|---|---|
| `cc` | any ISO country code of the 196 in the list (e.g. `af`, `gb`, `va`). The first 23 fit the compact code (us, de, fr, es, it, nl, pl, se, ie, pt, au, in, cn, ca, br, mx, za, ae, nz, sg, jp, ru, kr; Japan, Russia and South Korea are only used when asked for); the others are spelled out as `cc-xx` |
| `lang` | en, de, fr, es, it, nl, pl, sv, pt, zh, hi, ja, ru, ko |
| `date` | dmy `02/01/2006` · mdy `01/02/2006` · ymd `2006-01-02` · dot `02.01.2006` · longus `January 2, 2006` · longuk `2 January 2006` · short `2 Jan 2006` · cjk `2006年1月2日` |
| `sec` | single · press · multi · nested |
| `freq` | multi (several a day) · daily (one a day) · weekdays (1-3, Mon-Fri) · weekly (one a week) · monthly (one a month) |
| `js` | `on`: the site needs JavaScript (see below) |

**JavaScript-only sites** (`js-on`): HTML pages are an empty shell with a `<noscript>` notice. A
script re-requests the same URL with an `X-Render: content` header and swaps the returned page
(head and body) into the document, so links, headlines and text exist only after scripts run.
Status codes are unchanged (a 404 is still a 404), and assets, images, `feed.xml`, `sitemap.xml`
and `robots.txt` stay plain, so use them if a crawler should discover URLs without rendering.

In the spelled-out form keys are optional and may come in any order. A suffix that is not a valid option list is
not special: `my__site` is still just a site called "my  site". The site name without the
suffix is the site's identity, so changing an option keeps its design, name and staff
(articles change only when the sections do). `GET /_new?name=…&country=de&lang=de&date=ymd&structure=nested&freq=daily`
redirects to the matching site, for scripts and for the no-JavaScript form.

**Names in other scripts.** A site in Chinese, Hindi, Japanese, Russian or Korean shows its English name (the slug)
transliterated into its own script, e.g. `florist-news` becomes フロリスト・ネウス in Japanese, Флорист Неус in Russian and 프로리스트 네우스 in Korean. It is a
simple phonetic transliteration, not a translation, and the favicon initial follows it. In the
configurator, each language is listed by its own name and its English one, e.g. "日本語 (Japanese)".

## URL schemes

Each site picks (deterministically) one combination of:

| Part | Variants |
|---|---|
| Site kinds | ~68% regular sites with sections; ~18% **single "News" stream** (no sections); ~14% **company "Press releases" site** (no sections, no gallery/advertise pages, always About + Careers). |
| Authors | Each staff member is tied to 1–2 sections (their beat); an article's author is always picked from the people covering its section. Flat sites: whole newsroom (news) or a two-person comms team (press). |
| Sections | 4–7 of: world, local, business, technology, sports, culture, health, science, opinion, lifestyle. About half of the sites are **multi-level**: ~75% of their sections get 2–3 subsections (e.g. world → europe/americas/asia, sports → football/tennis/athletics, business → markets/startups/economy; 3 per section available, localised). Dropdown menus, sub-nav pills and breadcrumbs on those sites. |
| Articles | (the section part can be nested: `/world/europe/…`) `/world/2026-12-03-2-headline` · `/world/2026/12/03/headline` · `/2026/12/03/headline` · `/article/7262701` (prefix `article`/`story`/`post`/`a`/`read`/`view`/`item`) · `/world/7262701-headline` · `/world/7262701` · `/article?articleID=7262701` (endpoint `article`/`story`/`view`/`article.php`/`index.php`/`read.aspx`/`post`, param `articleID`/`id`/`p`/`storyId`/`aid`/`articleId`) |
| Extension | none, `.html` or `.htm` on path-style article, section and page URLs |

A parent section lists its subsections' articles too (some articles sit directly in the parent). Unknown sections are `404`.

Numeric IDs are per site (`offset + unixDay*100 + n`), so they look unrelated across sites but
are stable and decode back to the same article. Headline slugs are unique within a day.

**Every scheme's URLs work on every site**: a URL in another site's style (or a stale/hand-edited
one) is answered with a `301` to the site's own canonical URL. Links, sitemap and feed always use
the canonical form. Unknown IDs/slugs are `404`.

## Determinism

* Seeds are built from `(slug, calendar date, article number)` — never from "days ago".
  An article generated today is still there tomorrow, with the same content and the
  same date (it just has one more day of age).
* Dates and publish times use the site's own time zone. Articles whose publish time is
  still in the future are hidden (and 404), then appear unchanged.
* The generator is a tiny splitmix64 PRNG (`internal/service/rng`) over FNV-1a seeds,
  and text comes from per-language word banks/templates (`internal/service/lexicon`).
* **Changing the order of random draws, or the word banks, changes every site.** That is
  fine for a test service, but do it knowingly.

## Layout

```
cmd/main.go                      entrypoint (-a app -c config)
internal/app/api/...             fx app + submodules (config, controller, instrumentation, server, service)
internal/config/{app,server,site}
internal/controller/{site,status,metrics}   site = routing + html/template views
internal/service/site            profile, theme, categories, articles, pages
internal/service/{lexicon,geo,image,rng}    word banks, locations, artwork, PRNG
internal/server/api              gin router + http server
configs/api-config.tpl.yaml
```

## Development

### Prerequisites

- [Go](https://go.dev/) 1.27.3+ (see `go.mod`)
- [mise](https://mise.jdx.dev/): installs the pinned tool versions from `mise.toml`:
  - [golangci-lint](https://golangci-lint.run/) v2.15.0 (config: `.golangci.yaml`)
  - [mockery](https://vektra.github.io/mockery/) v3.9.0
- [just](https://just.systems/): task runner (see `justfile`)
- [fzf](https://github.com/junegunn/fzf) (optional): used by `just` with no arguments to pick a recipe

```shell
mise install
```

### Commands

```shell
just                # pick a recipe interactively (fzf)
just deps           # go mod tidy && go mod vendor
just init-configs   # copy configs/*.tpl.yaml → configs/*.yaml
just run            # http://localhost:8080/florist-news
just test           # go test -cover
just test-cover     # tests with an HTML coverage report
just lint           # golangci-lint run
```

`/_status` and `/_metrics` (Prometheus) are reserved; `/` shows a small landing page.
Configure history length, max articles per day and page size under `site:` in the config.

[actions-badge]: https://github.com/greencoda/sample-news-site-generator/actions/workflows/main.yml/badge.svg
[actions-url]: https://github.com/greencoda/sample-news-site-generator/actions/workflows/main.yml
[goversion-badge]: https://img.shields.io/badge/Go-1.27-%2300ADD8?logo=go
[goversion-url]: https://go.dev/doc/devel/release
[gocoverage-badge]: https://github.com/greencoda/sample-news-site-generator/wiki/coverage.svg
[gocoverage-url]: https://raw.githack.com/wiki/greencoda/sample-news-site-generator/coverage.html
