package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/rsdoiel/todo"
)

// exitStatusTable is the EXIT STATUS section, shared by the index and the
// exit-status topic. A test checks that every code and class is named.
const exitStatusTable = `0 (ok)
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

diff
: show what sync would change, and change nothing

check
: check that TODO.md can be read, and show what is linked to GitHub

help [TOPIC]
: show this page, or the page for a topic

version
: show the version

license
: show the license

Each verb also answers -h, -help and --help, and -version and -license work
as verbs.

# TOPICS

sync, diff, check, items, headings, help, version, license, exit-status
("todo help index" lists them with a line each)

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
license, diff, check, items, headings or exit-status; "todo help index" (or "topics")
lists them with a line each. "todo VERB -h", "-help" and "--help" show the same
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

const itemsHelp = `---
title: todo-items
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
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
`

const headingsHelp = `---
title: todo-headings
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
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
`

// topicList is the help topics in the order `todo help index` lists them, each
// with its one-line description. The Makefile's TOPICS is the same list (a test
// checks it), and every entry has a page in topics.
var topicList = []struct{ name, desc string }{
	{"sync", "synchronize TODO.md with GitHub issues"},
	{"diff", "show what a sync would change, and change nothing"},
	{"check", "check that TODO.md can be read and see what is linked to GitHub"},
	{"items", "what an item looks like and how to add a new issue"},
	{"headings", "the ## GitHub and ## Project headings"},
	{"help", "show the index page or a topic"},
	{"version", "show the version"},
	{"license", "show the license"},
	{"exit-status", "what the exit codes mean"},
}

const checkHelp = `---
title: todo-check
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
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
`

const diffHelp = `---
title: todo-diff
section: 7
header: user manual
footer: version {version} {release_hash}
date: {release_date}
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
`

var topics = map[string]string{
	"sync":        syncHelp,
	"diff":        diffHelp,
	"check":       checkHelp,
	"items":       itemsHelp,
	"headings":    headingsHelp,
	"help":        helpHelp,
	"version":     versionHelp,
	"license":     licenseHelp,
	"exit-status": exitStatusHelp,
}

// topicIndex is the text of `todo help index`: one line per topic, name then description.
func topicIndex() string {
	var b strings.Builder
	for _, t := range topicList {
		fmt.Fprintf(&b, "%-12s %s\n", t.name, t.desc)
	}
	return b.String()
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
	switch topic {
	case "":
	case "index", "topics":
		_, err := fmt.Fprint(stdout, topicIndex())
		return classedAs(classIO, err)
	default:
		t, ok := topics[topic]
		if !ok {
			return usageErrorf("no help for %q (todo help index lists the topics)", topic)
		}
		text = t
	}
	text = todo.FmtHelp(text, "todo", todo.Version, todo.ReleaseDate, todo.ReleaseHash)
	_, err := fmt.Fprint(stdout, text)
	return classedAs(classIO, err)
}
