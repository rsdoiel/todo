---
title: todo-check
section: 7
header: user manual
footer: version 0.0.3 3392a30
date: 2026-12-09
author: R. S. Doiel
---

# NAME

todo check

# SYNOPSIS

todo check

# DESCRIPTION

Reads the TODO.md in the current directory and says whether todo can read it
and what in it is tied to GitHub. It changes nothing and does not call gh, so
it works offline and without a login. A plain "## GitHub" heading still needs
the origin remote of the git repository here, which is read locally.

It does what "todo sync" does before it sends anything, so a file that passes
is one sync can read.

Standard output has one line per "## GitHub" or "## Project" heading, then the
linkage:

    line 5  ## GitHub (rsdoiel/todo)  4 linked, 1 new, 2 local
    linkage: 4 linked, 1 new; 2 local items under those headings

linked
: an "issue #N" or "issue OWNER/REPO#N" item

new
: an "issue #?" item, which the next sync creates

local
: a checkbox item under the heading with no "issue" reference, a note sync
  never sends

A file with no linkage prints "linkage: none, sync would send nothing". A TODO
list does not have to link to GitHub, so that is exit 0.

A note line starts "note:". It names something valid that was probably not
meant: a heading such as "## github" that is not read as a GitHub or Project
heading, and a "## GitHub" or "## Project" heading with no items.

A problem is the same error "todo sync" gives, with the line number, and check
stops at the first.

# EXIT STATUS

0 (ok)
: the file parses and resolves, linked to GitHub or not

2 (usage)
: an argument was given

65 (data)
: the file is malformed: a heading that does not parse, a bare "issue #N"
  under a "## Project" heading, or "issue #?" with no title

66 (no_input)
: TODO.md is missing, or a plain "## GitHub" heading has no origin remote
