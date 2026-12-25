# fintrack-reporting

Turns what a person recorded in FinTrack into a PDF. It keeps nothing: every
report reads the current data from the other services.

## Run

```bash
make run   # http://127.0.0.1:8083
```

`make` lists every target; `make ci` is what the pipeline runs.

## Versions

Tags are `v1`, `v2`, `v3`... The implementation before `v2` was written in OCaml
and lives on [GitLab](https://gitlab.com/andre.borbaaf2b/fintrack-reporting).
