---
title: todo-diff
section: 7
header: user manual
footer: version 0.0.3 3392a30
date: 2026-12-09
author: R. S. Doiel
---

# NAME

todo diff

# SYNOPSIS

todo diff

# DESCRIPTION

Says what "todo sync" would change, and changes nothing. It reads TODO.md and
asks GitHub, with calls that only read, then stops before anything is written
or sent: TODO.md is not written, no issue is created or closed, and the closing
question is not asked. gh must be logged in, as for sync.

Standard output is empty when nothing would change. Otherwise it is the change
to TODO.md as a unified diff, the file as it is against the file as sync would
write it, and a last line of counts like sync's, starting "diff:".

A change that is not in the file comes after the diff, one line each: "close
OWNER/REPO#N TITLE" for a checked item whose issue is still open, and
"create OWNER/REPO TITLE" for an "issue #?" item (a new issue has no number
yet, so its item shows no change in the diff). Each makes the answer "no".

# EXIT STATUS

0 (ok)
: TODO.md is in step with GitHub: sync would change nothing

1 (negative)
: the command ran correctly and the answer is no: sync would change something.
  Nothing is written to standard error.

2 (usage)
: an argument was given

65, 66, 69, 70, 74
: as for "todo sync"
