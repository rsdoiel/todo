
# TODO

**Superseded.** `todo` has moved into [workerkit](https://github.com/rsdoiel/workerkit) as `wk todo sync`, `wk todo diff` and `wk todo check`. They read the same `TODO.md` and give the same output and exit codes. This repository is kept for its history and for v0.0.4, the last release; new work goes to workerkit. Run `wk help todo` and `wk help todofile` there.

This project is a simple tool for making and working with a Markdown base TODO list. Its main feature is an ability to sync TODO items with GitHub via the `gh` cli.

## concept

GitHub provides a tool, `gh`, for command line interaction with the GitHub services. The `todo` cli uses that to retrieve issues and their body from GitHub for a specific project (example github.com/rsdoiel/todo). It reads a file in the current directory called TODO.md. It then synchronizes any elements that takes the form of list delimiter, checkbox, `issue {number}`. If the item is checked locally then it closes the open issue on GitHub with the matching issue number. If an issue on GitHub isn't in the TODO list it adds it to the TODO list.

## Example TODO.md file for github.com/rsdoiel/todo

```markdown

# Action Items

- [x] Draft a README.md for the project.
- [ ] Revise the draft README.md for the project.

## GitHub

- [ ] issue #1 Prototype the todo cli
      The prototype should contain both a command line DSL and a TUI when completed.

```

## Headings

`todo` reads `TODO.md` as CommonMark, split into sections by second level
headings. Only a second level heading starts a section, and a heading counts
only when it is written the plain way:

- `##` is at the start of the line (no indent) and is followed by a space or a
  tab. `#`, `###` and deeper headings do not start a section; an item under a
  `###` belongs to the `##` above it. Underlined (Setext) headings are not
  recognized, and neither is a `##` line inside a fenced code block.
- A closing run of `#` is ignored: `## GitHub ##` is `## GitHub`.
- The first word is matched exactly, `GitHub` or `Project`, capitalized as shown.
  `## github`, `## Github notes` and every other heading are local.

An item belongs to the nearest `##` heading above it. Items before the first
`##` heading are local.

`## GitHub`
: The repository named by the `origin` remote of the git repository in the
  current directory. With no `origin` remote this is an error (exit 66).

`## GitHub OWNER/REPO`
: That repository, for example `## GitHub rsdoiel/todo`. One file can hold
  several of these headings.

`## Project OWNER/N`
: Project number N of OWNER, a user or an organization, for example
  `## Project caltechlibrary/6`.

`## Project OWNER/N @ASSIGNEE`
: The same project, adding only the issues assigned to ASSIGNEE, a GitHub login
  with a leading `@`, or `@me` for whoever `gh` is logged in as. An item already
  in the file is still synchronized whoever it is assigned to.

A heading whose first word is `GitHub` or `Project` and that is not one of
these four forms is an error (exit 65, with the line number), and nothing is
sent to GitHub. That includes the older spelling `## Project OWNER #N`, extra
words after `## GitHub OWNER/REPO`, and a missing or non-positive project
number. Items under any other heading are local notes: `todo sync` never reads
them to GitHub or changes them.

## Items

An item is a list entry with a checkbox: `- [ ]` is open and `- [x]` is
checked. Only `-` is read as the bullet. A line that is not a checkbox item
belongs to the item above it if it is indented, and is otherwise just text that
`todo` leaves alone.

An item under a `## GitHub` or `## Project` heading is synchronized only if it
starts with `issue` and a reference after the checkbox:

| Written | Meaning |
|---|---|
| `- [ ] issue #12 Title` | issue 12 of the repository named by the `## GitHub` heading |
| `- [ ] issue owner/repo#12 Title` | issue 12 of a named repository (use this under `## Project`) |
| `- [ ] issue #? Title` | a new issue, created by the next `todo sync` |
| `- [ ] issue owner/repo#? Title` | a new issue in that repository, added to the project |

A checkbox item under those headings without `issue` and a reference is a local
note.

## Adding an issue

Under a `## GitHub` heading, write an item with `#?` where the number goes, then
run `todo sync` in the directory that holds `TODO.md`, with `gh` logged in:

```markdown
## GitHub

- [ ] issue #? Make the manual say what an item looks like
      The body is the lines after the title, indented to line up under the
      title text.

      A blank line inside the body is kept.
```

Sync runs `gh issue create` and writes the number GitHub assigns in place of
the `?`:

```markdown
- [ ] issue #7 Make the manual say what an item looks like
      The body is the lines after the title, indented to line up under the
      title text.

      A blank line inside the body is kept.
```

### What becomes the issue title

The title is the rest of the checkbox line after the reference, as written. It
is one line, and it is sent as it is, without any markup removed. Write it as
plain text: a title that starts with `#`, `>`, `-`, `+`, `*`, a number and a
period, or `[ ]` is sent with that start, but when `todo sync` next reads the
issue back it strips them from the line in `TODO.md`, so the file and GitHub
then disagree. A title cannot continue onto the next line; the next line is the
body. An item with `issue #?` and no title is an error (exit 65) and nothing is
created.

### What becomes the issue body

The body is the indented lines that follow the title line, up to the first
checkbox item nested under it.

- Lines are indented to line up under the title text, six columns after the
  `-`. Any indent is accepted when reading; up to six columns are removed from
  each line, and any further indent is kept as part of the text, so an indented
  code block stays indented.
- A body ends at the next item at the same level, a heading, or the end of the
  file. Blank lines at the end are not part of it, and blank lines inside it are
  kept.
- The first checkbox line indented less than ten columns starts a child item.
  The child item and everything after it are not sent: they stay in `TODO.md`
  as your own sub-tasks. To put a task list in the issue body, write those lines
  at ten columns or more (four columns deeper than the rest of the body), or put
  them in a fenced code block.
- That four column step is the rule for any body line that begins with `#`, `>`,
  `-`, `+`, `*` or a number and a period: written four columns deeper than the
  body, it is read as body text and not as a heading, a quote or a list, and the
  four columns are removed before the body is sent. Lines inside a fenced code
  block are never changed.
- An issue with no body lines is created with an empty body.

### After the first sync

The item is an ordinary synchronized item. GitHub is the source of truth for
its title and body, so a later edit to either in `TODO.md` is overwritten by
GitHub's text on the next sync. Edit the issue on GitHub, or edit the item
before the first sync. The one exception is nested checkbox items: they are
yours, and a sync keeps them.

Checking the box (`- [x]`) closes the issue on the next sync. First `todo`
shows the issue and asks `add a comment? y/n`; `y` opens `VISUAL` or `EDITOR`
for a closing comment.

## Checking and comparing

Two verbs change nothing, so they are safe to run any time.

`todo check` says whether `todo` can read `TODO.md` and what in it is tied to
GitHub. It does not call `gh`, so it works offline:

```
line 7  ## GitHub (rsdoiel/todo)  4 linked, 1 new, 2 local
linkage: 4 linked, 1 new; 2 local items under those headings
```

*linked* is an `issue #N` item, *new* is `issue #?`, and *local* is a checkbox
item under that heading with no `issue` reference. A list does not have to link
to GitHub: a file with no linkage prints `linkage: none, sync would send
nothing` and is fine. A problem is the same error `todo sync` gives, with the
line number (exit 65), and a missing `TODO.md` is exit 66.

`todo diff` says what `todo sync` would change. It reads GitHub with `gh`, then
stops before writing or sending anything. Output is the change to `TODO.md` as
a unified diff, then the changes on GitHub that are not in the file, then
counts:

```
--- TODO.md
+++ TODO.md (after sync)
@@ -7,3 +7,4 @@
 - [ ] issue #1 Prototype the todo cli
+- [ ] issue #8 Added on GitHub since the last sync
close rsdoiel/todo#5 Make the manual page say how to add a new issue
create rsdoiel/todo Describe the problem
diff: 1 added, 0 updated, 0 checked, 1 closed, 1 created, 0 failed
```

When `TODO.md` is already in step with GitHub it prints nothing and exits 0. When a
sync would change something it exits 1, so a script can ask whether a sync is
needed. Other errors use the exit codes in `todo help exit-status`.
