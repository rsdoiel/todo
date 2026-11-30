---
title: todo
abstract: |-
  This is a simple program for managing a Markdown based TODO list that can be integrated with GitHub issues.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: 0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/todo
version: 0.0.2
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4

keywords:
  - TODO
  - Markdown
  - GitHub

date_released: 2026-11-30
---

About this software
===================

## todo 0.0.2

`todo sync` synchronizes `## Project OWNER/N [@ASSIGNEE]` headings (the open issues of a GitHub Project, optionally only those assigned to a person), including creating issues under them and adding them to the project; it needs the project scope on the gh token. It also adds a plain `## GitHub` heading, with the repository's open issues under it, to a TODO.md that has none, when the directory is a git repository whose origin is on github.com.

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


