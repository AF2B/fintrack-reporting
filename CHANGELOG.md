# Changelog

What each version brought. The newest one comes first.

## v11 (2027-01-01)

- The service is written in Clojure, over the Borba framework, with the same routes and the same pages
- A route and a setting are data, in one file

## v10 (2026-12-31)

- A program that cannot start tells the reason in one line, such as the setting that is missing

## v9 (2026-12-31)

- The service is written in Haskell, with the same routes and the same pages
- When every document takes too long, a report answers `503` after 10 seconds instead of waiting for its turn until the end
- Settings only come from the environment: the YAML file of `--config` is gone
- Four pipelines check the format, the tests, the documentation and the security

## v8 (2026-12-26)

- Answer that the service is busy instead of waiting forever

## v7 (2026-12-25)

- Accept the 22 built-in categories

## v6 (2026-12-25)

- Reports without empty boxes in place of emoji

## v5 (2026-12-25)

- Long texts inside the columns of the PDF

## v4 (2026-12-25)

- Download the PDF report of the whole history

## v3 (2026-12-25)

- Show the goals in the PDF report

## v2 (2026-12-25)

- Download the PDF report of a month

## v1 (2026-09-27)

- The implementation in OCaml, which lives on GitLab
