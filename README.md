# fintrack-reporting

Turns what a person recorded in FinTrack into a PDF. It keeps nothing: every
report reads the current data from the other services. Haskell and [Typst](https://typst.app).

[![Quality](https://github.com/AF2B/fintrack-reporting/actions/workflows/quality.yml/badge.svg?branch=main)](https://github.com/AF2B/fintrack-reporting/actions/workflows/quality.yml)
[![Tests](https://github.com/AF2B/fintrack-reporting/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/AF2B/fintrack-reporting/actions/workflows/test.yml)
[![Documentation](https://github.com/AF2B/fintrack-reporting/actions/workflows/docs.yml/badge.svg?branch=main)](https://github.com/AF2B/fintrack-reporting/actions/workflows/docs.yml)
[![Security](https://github.com/AF2B/fintrack-reporting/actions/workflows/security.yml/badge.svg?branch=main)](https://github.com/AF2B/fintrack-reporting/actions/workflows/security.yml)
[![Version](https://img.shields.io/github/v/tag/AF2B/fintrack-reporting?label=version)](https://github.com/AF2B/fintrack-reporting/tags)

- [Run](#run)
- [Architecture](#architecture)
- [API](#api)
- [Development](#development)
- [Versions](#versions)

## Run

```bash
make run   # http://127.0.0.1:8083
```

`make` lists every target. The first run downloads the pinned Typst.

| Setting | What it is | Default |
|---|---|---|
| `LEDGER_URL`, `GOALS_URL` | the services that have the data | `http://127.0.0.1:8081` and `:8082` |
| `TYPST_BINARY`, `FONTS_DIR` | what draws the PDF | `bin/typst` and `fonts` |
| `LISTEN_ADDRESS` | where it answers | `:8083` |
| `ADMIN_ADDRESS` | where the metrics are | `127.0.0.1:9093` |
| `TIME_ZONE` | the zone that says which day is today | `America/Sao_Paulo` |
| `LOG_LEVEL` | `debug`, `info`, `warning` or `error` | `info` |

## Architecture

An arrow means "imports". `Document` only decides what a page says; it does not know
where the data comes from, nor how the PDF is drawn.

```mermaid
flowchart TD
  main["FinTrack.Reporting<br/>settings and start"] --> api["Api<br/>routes and answers"]
  api --> source["Source<br/>client of ledger and goals"]
  api --> document["Document<br/>what goes on each page"]
  api --> typst["Typst<br/>runs the compiler"]
  source --> content["Content<br/>what the services tell"]
  document --> content
  content --> domain["fintrack-domain<br/>money and dates"]
```

From the request to the PDF of a month:

```mermaid
%%{init: {"sequence": {"actorMargin": 15, "width": 120, "mirrorActors": false}}}%%
sequenceDiagram
  participant G as gateway
  participant R as reporting
  participant L as ledger
  participant O as goals
  participant T as Typst
  G->>R: GET /reports/<br/>months/2026-12
  par at the same time
    R->>L: entries and totals<br/>of the month
    L-->>R: numbers already<br/>calculated
  and
    R->>L: categories
    L-->>R: names
  and
    R->>O: goals
    O-->>R: goals as they<br/>are today
  end
  R->>R: chooses what goes<br/>on each page
  Note over R,T: one document per core,<br/>the others wait
  R->>T: template and data,<br/>through memory
  T-->>R: PDF
  R-->>G: fintrack-2026-12.pdf
```

## API

Every request carries `X-Owner-ID`, set by the
[gateway](https://github.com/AF2B/fintrack-gateway).

| Path | Report |
|---|---|
| `/reports/months/{month}` | totals, income against expense, top 5 categories and top 10 expenses of a month, and every goal as it is today |
| `/reports/history` | the same totals over everything that was archived, and the comparison between months |

The numbers come ready from the services: a report never recalculates them.

## Development

It needs GHC 9.12.4 and cabal 3.16 ([ghcup](https://www.haskell.org/ghcup/)),
`fourmolu`, `hlint`, Docker and the library of PostgreSQL (`libpq-dev` on Ubuntu,
`postgresql-libs` on Arch).

Run `make` to list the targets. `make ci` runs what the pipelines run.

| Pipeline | What it does |
|---|---|
| [Quality](.github/workflows/quality.yml) | format and lint |
| [Tests](.github/workflows/test.yml) | build without warnings and every test |
| [Documentation](.github/workflows/docs.yml) | reference of every public name, and links |
| [Security](.github/workflows/security.yml) | secrets in the history and known vulnerabilities |

They are written once, in [`fintrack`](https://github.com/AF2B/fintrack/tree/main/.github/workflows).
The same repository builds the image and the final program, which has every service inside.

## Versions

Tags are `v1`, `v2`, `v3`... The [changelog](CHANGELOG.md) says what each one
brought. The implementation before `v2` was written in OCaml and lives on
[GitLab](https://gitlab.com/andre.borbaaf2b/fintrack-reporting); the one from `v2` to `v8`
was written in Go.
