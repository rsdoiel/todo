---
title: todo-help
section: 7
header: user manual
footer: version 0.0.1 0a3f779
date: 2026-11-30
author: R. S. Doiel
---

# NAME

todo help

# SYNOPSIS

todo help [TOPIC]

todo VERB -h

# DESCRIPTION

Shows the index page, or the page for one topic: sync, help, version,
license or exit-status. "todo VERB -h", "-help" and "--help" show the same
page as "todo help VERB". An unknown topic is a usage error.

# EXIT STATUS

0 (ok)
: the page was shown

2 (usage)
: an unknown topic, or more than one
