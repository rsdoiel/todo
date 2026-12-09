---
title: todo-headings
section: 7
header: user manual
footer: version 0.0.2 98d27dc
date: 2026-11-30
author: R. S. Doiel
---

# NAME

todo headings

# SYNOPSIS

## GitHub [OWNER/REPO]

## Project OWNER/N [@ASSIGNEE]

# DESCRIPTION

Two headings in TODO.md say which items todo sync sends to GitHub. Items under
any other heading are local notes and are never changed.

"## GitHub" with no name means the origin remote of the git repository in the
current directory (exit 66 if it has none). "## GitHub OWNER/REPO" names the
repository, for example "## GitHub rsdoiel/todo". Items under it are written
"issue #N", or "issue #?" to create one.

"## Project OWNER/N" synchronizes project number N of OWNER, a user or an
organization. Each item names its repository: "issue OWNER/REPO#N", or
"issue OWNER/REPO#?" to create one. "## Project OWNER/N @ASSIGNEE" adds only
the issues assigned to that GitHub login, or to you with @me. The gh token
needs the project scope.

A heading that does not parse is an error (exit 65). See "todo help sync" for
what a sync does under each, and "todo help items" for the item format.

# EXIT STATUS

65 (data)
: a heading that does not parse, or an item that does not fit its heading

66 (no_input)
: a plain "## GitHub" heading in a directory with no origin remote
