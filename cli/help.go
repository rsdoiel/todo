package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/rsdoiel/todo"
)

// exitStatusTable is the EXIT STATUS section, shared by the index and the
// exit-status topic. A test checks that every code and class is named.
const exitStatusTable = `0 (ok)
: success; a sync that changes nothing is 0

1 (negative)
: the command ran correctly and the answer is no; nothing in this version returns it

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
`

const indexHelp = `---
title: todo
section: 1
header: user manual
footer: version {version} {release_hash}
date: {release_date}
author: R. S. Doiel
---

# NAME

todo

# SYNOPSIS

todo VERB [OPTIONS]

todo help [TOPIC]

# DESCRIPTION

todo keeps a Markdown TODO.md list and synchronizes the items under its
"## GitHub" and "## Project" headings with the issues of a GitHub repository or
a GitHub Project, using the gh command line tool.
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

` + exitStatusTable

const syncHelp = `---
title: todo-sync
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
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

` + exitStatusTable

const helpHelp = `---
title: todo-help
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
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
`

const versionHelp = `---
title: todo-version
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
author: R. S. Doiel
---

# NAME

todo version

# SYNOPSIS

todo version

# DESCRIPTION

Writes the version and the git hash it was built from. "-version" and
"--version" do the same.

# EXIT STATUS

0 (ok)
: success

2 (usage)
: an argument was given
`

const licenseHelp = `---
title: todo-license
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
author: R. S. Doiel
---

# NAME

todo license

# SYNOPSIS

todo license

# DESCRIPTION

Writes the license text. "-license" and "--license" do the same.

# EXIT STATUS

0 (ok)
: success

2 (usage)
: an argument was given
`

const exitStatusHelp = `---
title: todo-exit-status
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
author: R. S. Doiel
---

# NAME

todo exit status

# DESCRIPTION

todo follows the workspace exit-code convention. An error is one line on
standard error, prefixed "todo: ".

# EXIT STATUS

` + exitStatusTable

var topics = map[string]string{
	"sync":        syncHelp,
	"help":        helpHelp,
	"version":     versionHelp,
	"license":     licenseHelp,
	"exit-status": exitStatusHelp,
}

// topicNames lists the topics, sorted, for messages.
func topicNames() string {
	var names []string
	for n := range topics {
		names = append(names, n)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

func isHelpFlag(arg string) bool { return arg == "-h" || arg == "-help" || arg == "--help" }

/** showHelp writes the index page, or the page for one topic, with the
 * version placeholders filled in.
 *
 * Parameters:
 *   stdout (io.Writer) — where the page goes.
 *   topic  (string)    — "" for the index.
 *
 * Returns:
 *   error — a usage error for an unknown topic; an io-class error if the write fails.
 *
 * Example:
 *   err := showHelp(os.Stdout, "sync")
 */
func showHelp(stdout io.Writer, topic string) error {
	text := indexHelp
	if topic != "" {
		t, ok := topics[topic]
		if !ok {
			return usageErrorf("no help topic %q (topics: %s)", topic, topicNames())
		}
		text = t
	}
	text = todo.FmtHelp(text, "todo", todo.Version, todo.ReleaseDate, todo.ReleaseHash)
	_, err := fmt.Fprint(stdout, text)
	return classedAs(classIO, err)
}
