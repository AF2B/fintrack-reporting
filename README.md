# fintrack-reporting

Turns what a person recorded in FinTrack into a PDF. It keeps nothing: every
report reads the current data from the other services.

[![CI](https://github.com/AF2B/fintrack-reporting/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/AF2B/fintrack-reporting/actions/workflows/ci.yml)
[![Version](https://img.shields.io/github/v/tag/AF2B/fintrack-reporting?label=version)](https://github.com/AF2B/fintrack-reporting/tags)

- [Run](#run)
- [Architecture](#architecture)
- [API](#api)
- [Look at a report](#look-at-a-report)
- [Versions](#versions)

## Run

```bash
make run   # http://127.0.0.1:8083
```

`make` lists every target; `make ci` is what the pipeline runs.

## Architecture

An arrow means "imports". `report` only decides what a page says; it does not know
where the data comes from, nor how the PDF is drawn. The packages of support
(`httpserver`, `logging` and `telemetry`) are left out.

```mermaid
flowchart TD
  cmd["cmd<br/>settings and start"] --> httpapi["httpapi<br/>routes and answers"]
  cmd --> source["source<br/>client of ledger and goals"]
  cmd --> typeset["typeset<br/>runs Typst"]
  httpapi --> report["report<br/>content and template"]
  httpapi --> typeset
  source --> report
  report --> domain["fintrack-domain<br/>money and dates"]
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

## Look at a report

```bash
REPORT_OUTPUT=/tmp make test
```

The tests then leave a PDF of synthetic data in that directory.

## Versions

Tags are `v1`, `v2`, `v3`... The implementation before `v2` was written in OCaml
and lives on [GitLab](https://gitlab.com/andre.borbaaf2b/fintrack-reporting).
