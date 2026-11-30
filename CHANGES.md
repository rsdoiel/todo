
# Change log

## v0.0.2, 2026-11-30

- `todo sync` adds a plain `## GitHub` heading to a `TODO.md` that has none, with the repository's open issues under it, when the directory is a git repository whose `origin` is on github.com. Anywhere else it leaves the file alone. Before, only a missing `TODO.md` got the heading.

## v0.0.1, 2026-11-30

First prototype. `todo sync` synchronizes a Markdown `TODO.md` with GitHub issues through the `gh` cli.

- `todo sync` reads `TODO.md` in the current directory. Under `## GitHub [OWNER/REPO]` headings it adds open issues as unchecked items, replaces the title and body of an item from its open issue (GitHub is the source of truth), checks an item whose issue was closed, closes the issue of a checked item after the prompt `add a comment? y/n` (`y` opens `VISUAL`, else `EDITOR`, on a file starting `closing comment`), and creates an issue for an item written `issue #?`. Local items are never changed. The file is created when it is missing and the repository has open issues.
- GitHub titles and bodies that look like Markdown (a leading `#`, `>`, `-`, `1.`, `[ ]`) are written so they stay plain text in the list.
- gh is checked before `TODO.md` is read: gh missing, not logged in, or GitHub not reachable is exit 69 and leaves the file as it was.
- A gh call that fails part way does not stop the sync: it finishes what it can, writes the file, prints the counts and exits 74.
- `help [TOPIC]`, `version` and `license`, and their `-h`, `-help`, `--help`, `-version` and `-license` forms. Exit status follows the workspace convention (0, 1, 2, 65, 66, 69, 70, 74, 78); `todo help exit-status` lists it.
- Not in this version: `## Project OWNER #N` headings (skipped with a warning), the `add`, `delete`, `check`, `uncheck` and `search` verbs, the TUI and the configuration file.
