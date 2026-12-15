---
title: todo
abstract: |-
  Superseded by wk todo, in workerkit. This is a simple program for managing a Markdown based TODO list that can be integrated with GitHub issues.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: 0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/todo
version: 0.0.4
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4

keywords:
  - TODO
  - Markdown
  - GitHub

date_released: 2026-12-15
---

About this software
===================

## todo 0.0.4

Final release. todo is superseded by `wk todo sync`, `wk todo diff` and `wk todo check` in workerkit (github.com/rsdoiel/workerkit), which read the same TODO.md, give the same output and exit codes, and move the specification (TODO_SPEC.md) and the help topics with them. This version changes no behavior; it marks the project as moved. The repository is kept, not deleted.

## Authors

- [R. S. Doiel](0000-0003-0900-6903)






Superseded by wk todo, in workerkit. This is a simple program for managing a Markdown based TODO list that can be integrated with GitHub issues.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/todo)
  - [Issue Tracker](https://github.com/rsdoiel/todo/issues)

## Programming languages

- Go >= 1.27.4




## Software Requirements

- Go >= 1.27.4
- gh (the GitHub CLI, runtime; developed against 2.105.0)
- git (runtime, for the origin remote of a plain "## GitHub" heading)


## Software Suggestions

- CMTools >= 0.0.46
- Pandoc >= 3.9
- GNU Make >= 3
- jq, zip and the GitHub CLI (gh), to cut a release
- Bash or PowerShell


