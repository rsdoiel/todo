---
title: todo
section: 1
header: user manual
footer: version 0.0.1 0a3f779
date: 2026-11-30
author: R. S. Doiel
---

# NAME

todo

# SYNOPSIS

todo VERB [OPTIONS]

todo help [TOPIC]

# DESCRIPTION

todo keeps a Markdown TODO.md list and synchronizes the items under its
"## GitHub" headings with GitHub issues, using the gh command line tool.
Run it in the directory that holds TODO.md.

# VERBS

sync
: synchronize TODO.md with GitHub issues

help [TOPIC]
: show this page, or the page for a topic

version
: show the version

license
: show the license

Each verb also answers -h, -help and --help, and -version and -license work
as verbs.

# TOPICS

sync, help, version, license, exit-status

# ENVIRONMENT

VISUAL, EDITOR
: the editor for a closing comment, VISUAL first, split into words so a value
  such as "code -w" works. With neither set, sync says so and asks again.

# EXIT STATUS

0 (ok)
: success; a sync that changes nothing is 0

1 (negative)
: the command ran correctly and the answer is no; nothing in v0.0.1 returns it

2 (usage)
: bad command line, nothing attempted: unknown verb or option, wrong argument count

65 (data)
: TODO.md is malformed, for example a "## GitHub" or "## Project" heading that
  does not parse, or an "issue #?" item with no title

66 (no_input)
: TODO.md is missing and sync cannot create it (or has no open issues to create
  it from), or a plain "## GitHub" heading has no origin remote to name the
  repository

69 (unavailable)
: gh is not installed, gh is not authenticated, or GitHub cannot be reached;
  the message says which

70 (internal)
: a bug, or an error nothing classified

74 (io)
: a read or write failed part way, including a gh call that fails during a sync;
  the sync finishes what it can, writes TODO.md, prints the counts and exits
  with the class of the first failure

78 (config)
: the configuration file is present but wrong; v0.0.1 reads none
