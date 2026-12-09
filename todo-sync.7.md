---
title: todo-sync
section: 7
header: user manual
footer: version 0.0.3 3392a30
date: 2026-12-09
author: R. S. Doiel
---

# NAME

todo sync

# SYNOPSIS

todo sync

# DESCRIPTION

Synchronizes the TODO.md in the current directory with GitHub issues, through
gh. GitHub is the source of truth for synchronized items. If TODO.md does not
exist and the repository has open issues, it is created.

For each "## GitHub [OWNER/REPO]" heading, in file order (a plain
"## GitHub" means the origin remote of the git repository here):

1. Fetch the open issues.
2. Add an open issue that has no item, as an unchecked item.
3. Update an unchecked item whose issue is open: its title and body are
   replaced with GitHub's, so a local edit is overwritten.
4. Check an unchecked item whose issue is closed. The item stays in the list.
5. Close a checked item whose issue is still open, after the closing prompt.
6. Create an issue for an item written "issue #?" and put the number it gets
   in its place.

Items that are not "issue" items, and everything under any other heading, are
local notes and are never changed. Only open issues are added; labels and
comments are not synchronized.

If TODO.md has no "## GitHub" heading, the directory is a git repository whose
origin is on github.com, and that repository has open issues, a plain
"## GitHub" heading is added at the end of the file with the issues under it.
Anywhere else nothing is added.

gh is checked before TODO.md is read, so a missing or logged out gh leaves the
file as it was.

# PROJECT HEADINGS

"## Project OWNER/N" synchronizes project number N of OWNER, a user or an
organization, for example "## Project caltechlibrary/6". With an assignee,
"## Project OWNER/N @ASSIGNEE" (a GitHub login, or @me), only the issues
assigned to that person are added; an item already in the file is still
synchronized, whoever it is assigned to.

A project spans repositories, so each item names its repository:
"issue OWNER/REPO#N", or "issue OWNER/REPO#?" to create one. A bare
"issue #N" under a Project heading is an error (exit 65). The six steps above
apply. Creating an issue under a Project heading also adds it to the project
(gh project item-add); if the add fails, the issue and its number are kept, the
failure is counted, and the issue is not added to the project again. Pull
requests and draft items of a project are never added.

Project headings need the project scope on the gh token: read:project (or
project) to read, project to create. Add it with "gh auth refresh -s project".
Sync checks before it reads anything and exits 69 if it is missing.

# CLOSING AN ISSUE

Before an issue is closed, its number, title and body are written to standard
output, then "add a comment? y/n" is read from standard input. "y" or "yes"
opens the editor (VISUAL, else EDITOR) on a file whose first line is
"closing comment"; what is saved, less that line, is sent with the close. "n",
"no", an empty reply and end of input close with no comment. With no editor
set, or an editor that fails, the message goes to standard error and the
question is asked again. The comment is not kept in TODO.md.

# OUTPUT

One line of counts on standard output: added, updated, checked, closed,
created and failed. If a gh call fails part way, sync finishes the rest,
writes TODO.md, prints the counts, reports later failures on standard error,
and exits with the class of the first.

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
