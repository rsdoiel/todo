---
title: todo-exit-status
section: 7
header: user manual
footer: version 0.0.3 3392a30
date: 2026-12-09
author: R. S. Doiel
---

# NAME

todo exit status

# DESCRIPTION

todo follows the workspace exit-code convention. An error is one line on
standard error, prefixed "todo: ".

# EXIT STATUS

0 (ok)
: success; a sync that changes nothing is 0

1 (negative)
: the command ran correctly and the answer is no: "todo diff" found that a sync
  would change something

2 (usage)
: bad command line, nothing attempted: unknown verb or option, wrong argument count

65 (data)
: TODO.md is malformed, for example a "## GitHub" or "## Project" heading that
  does not parse, an item under a "## Project" heading that names no repository,
  or an "issue #?" item with no title

66 (no_input)
: TODO.md is missing and sync cannot create it (or has no open issues to create
  it from), or a plain "## GitHub" heading has no origin remote to name the
  repository

69 (unavailable)
: gh is not installed, gh is not authenticated, GitHub cannot be reached, or
  the gh token lacks the project scope a "## Project" heading needs; the
  message says which

70 (internal)
: a bug, or an error nothing classified

74 (io)
: a read or write failed part way, including a gh call that fails during a sync
  and an issue that was created but could not be added to its project (the
  issue and its number are kept); the sync finishes what it can, writes
  TODO.md, prints the counts and exits with the class of the first failure

78 (config)
: the configuration file is present but wrong; this version reads none
