---
title: todo-help
section: 7
header: user manual
footer: version 0.0.3 3392a30
date: 2026-12-09
author: R. S. Doiel
---

# NAME

todo help

# SYNOPSIS

todo help [TOPIC]

todo VERB -h

# DESCRIPTION

Shows the index page, or the page for one topic: sync, help, version,
license, diff, check, items, headings or exit-status; "todo help index" (or "topics")
lists them with a line each. "todo VERB -h", "-help" and "--help" show the same
page as "todo help VERB". An unknown topic is a usage error.

# EXIT STATUS

0 (ok)
: the page was shown

2 (usage)
: an unknown topic, or more than one
