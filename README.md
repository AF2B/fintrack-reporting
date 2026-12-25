# fintrack-reporting

Turns what a person recorded in FinTrack into a PDF. It keeps nothing: every
report reads the current data from the other services.

## Run

```bash
make run   # http://127.0.0.1:8083
```

`make` lists every target; `make ci` is what the pipeline runs.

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
