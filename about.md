---
title: todo
abstract: |-
  This is a simple program for managing a Markdown based TODO list that can be integrated with GitHub issues.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: 0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/todo
version: 0.0.3
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4

keywords:
  - TODO
  - Markdown
  - GitHub

date_released: 2026-12-09
---

About this software
===================

## todo 0.0.3

`todo check` reads TODO.md and reports what is tied to GitHub without calling gh; a file with no GitHub linkage is fine. `todo diff` shows what `todo sync` would change (a unified diff of TODO.md, then the close and create lines for GitHub) and exits 1 when a sync would change something. `todo help index` lists the help topics, with new `items` and `headings` topics that say how to add an issue and what becomes its title and body. A new issue is created without leading blank lines in its body.

## Authors

- [R. S. Doiel](0000-0003-0900-6903)






This is a simple program for managing a Markdown based TODO list that can be integrated with GitHub issues.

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


