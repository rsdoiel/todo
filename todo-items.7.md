---
title: todo-items
section: 7
header: user manual
footer: version 0.0.3 3392a30
date: 2026-12-09
author: R. S. Doiel
---

# NAME

todo items

# SYNOPSIS

- [ ] issue #? TITLE

# DESCRIPTION

An item is a Markdown checkbox line. To add a new GitHub issue, write an item
whose reference is "issue #?" under a "## GitHub" heading in TODO.md, then run
"todo sync" from the directory that holds TODO.md, with gh logged in:

    ## GitHub

    - [ ] issue #? Make the manual say what an item looks like
          The body is the lines after the title, indented to line up under
          the title text.

          A blank line inside the body is kept.

After the sync the "?" is replaced by the number GitHub assigns:

    - [ ] issue #7 Make the manual say what an item looks like

# THE TITLE AND THE BODY

The title is on the checkbox line. An "issue #?" item with no title is an
error (exit 65).

The body is the lines after it, indented to line up under the title text, six
columns after the "-"; any indent is accepted when a file is read. Blank lines
at the start and the end of a body are dropped. A body line that begins with
"#", ">", "-", "+", "*" or a number and a period is written four columns
deeper so it stays body text and is not read as a heading, a list or a child
item; that extra indent is taken off again on the next read.

A new issue's body stops at the first checkbox item nested under the item,
that is a "- [ ]" or "- [x]" line indented less than ten columns. That
checkbox and everything after it are not sent: they stay in TODO.md as your own
sub-tasks, and a sync keeps them. To put a task list in the issue body, write
those lines at ten columns or more, or inside a fenced code block. The title is
sent as written, on one line, with no markup removed, so write it as plain
text.

# WHERE AN ITEM GOES

Only items under a "## GitHub" or "## GitHub OWNER/REPO" heading are sent to
GitHub, and a plain "## GitHub" means the origin remote of the git repository
in the current directory. Under a "## Project OWNER/N" heading an item names
its repository, "issue OWNER/REPO#?", and "issue #?" there is an error (exit
65). Nothing outside those headings is ever sent to GitHub. See
"todo help headings".

# AFTER THE FIRST SYNC

The item is an ordinary synchronized item. GitHub is the source of truth for
it, so a later edit to its title or body in TODO.md is overwritten by GitHub's
text on the next sync. Edit the issue on GitHub, or edit the item before the
first sync.

# CLOSING

Checking the box, "- [x]", closes the issue on the next sync, after the
closing-comment prompt (see "todo help sync").

# EXIT STATUS

0 (ok)
: success

65 (data)
: an "issue #?" item with no title, or "issue #?" under a "## Project"
  heading
