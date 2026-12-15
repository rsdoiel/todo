
# Change log

## v0.0.4, 2026-12-15

Final release. `todo` is superseded by `wk todo sync`, `wk todo diff` and `wk todo check` in workerkit. They read the same `TODO.md` and give the same output and exit codes; the specification (`TODO_SPEC.md`) and the help topics moved with them. This version changes no behavior. The project is marked as moved in `codemeta.json`, and the repository is kept.

## v0.0.3, 2026-12-09

- `todo check` reads TODO.md and reports what is tied to GitHub, without calling gh. A file with no GitHub linkage is fine (exit 0); a malformed one is exit 65.
- `todo diff` shows what `todo sync` would change: a unified diff of TODO.md, then the `close` and `create` lines for changes on GitHub, then counts. It changes nothing, prints nothing when TODO.md is in step (exit 0), and exits 1 when a sync would change something.
- `todo help index` (alias `topics`) lists the help topics with a line each; an unknown topic says where the list is. New topics `items` (what an item looks like, how to add an issue, what becomes its title and body) and `headings` (the `## GitHub` and `## Project` headings).
- A new issue is created without leading blank lines in its body. Its body stops at the first nested checkbox item, which stays in TODO.md as a local sub-task; the manual and README now say what becomes the title and the body.

## v0.0.2, 2026-11-30

- `## Project OWNER/N` headings are synchronized. They work like a `## GitHub` heading, for the open issues of a GitHub Project (a user's or an organization's), with the same add, update, check, close and create steps. Because a project spans repositories, an item names its repository: `issue OWNER/REPO#N`, or `issue OWNER/REPO#?` to create one. A bare `issue #N` under a Project heading is a data error (exit 65). Pull requests and draft items of a project are never added.
- `## Project OWNER/N @ASSIGNEE` (a GitHub login, or `@me`) adds only the issues assigned to that person. An item already in the file is still synchronized, whoever the issue is assigned to; `todo sync` reads the project's open issues once for them and once for the assignee.
- Creating an issue under a Project heading also adds it to the project. If the add fails the issue and its number are kept, the failure is counted (exit 74) and the issue is not added to the project again.
- Project headings need the `project` scope on the `gh` token (`read:project` is enough to read). `todo sync` checks it, from the token's `X-OAuth-Scopes`, before it reads or changes anything, and a missing scope is exit 69 with the hint `gh auth refresh -s project`. The older spelling `## Project OWNER #N` is not accepted.
- `todo sync` adds a plain `## GitHub` heading to a `TODO.md` that has none, with the repository's open issues under it, when the directory is a git repository whose `origin` is on github.com. Anywhere else it leaves the file alone. Before, only a missing `TODO.md` got the heading.

## v0.0.1, 2026-11-30

First prototype. `todo sync` synchronizes a Markdown `TODO.md` with GitHub issues through the `gh` cli.

- `todo sync` reads `TODO.md` in the current directory. Under `## GitHub [OWNER/REPO]` headings it adds open issues as unchecked items, replaces the title and body of an item from its open issue (GitHub is the source of truth), checks an item whose issue was closed, closes the issue of a checked item after the prompt `add a comment? y/n` (`y` opens `VISUAL`, else `EDITOR`, on a file starting `closing comment`), and creates an issue for an item written `issue #?`. Local items are never changed. The file is created when it is missing and the repository has open issues.
- GitHub titles and bodies that look like Markdown (a leading `#`, `>`, `-`, `1.`, `[ ]`) are written so they stay plain text in the list.
- gh is checked before `TODO.md` is read: gh missing, not logged in, or GitHub not reachable is exit 69 and leaves the file as it was.
- A gh call that fails part way does not stop the sync: it finishes what it can, writes the file, prints the counts and exits 74.
- `help [TOPIC]`, `version` and `license`, and their `-h`, `-help`, `--help`, `-version` and `-license` forms. Exit status follows the workspace convention (0, 1, 2, 65, 66, 69, 70, 74, 78); `todo help exit-status` lists it.
- Not in this version: `## Project OWNER #N` headings (skipped with a warning), the `add`, `delete`, `check`, `uncheck` and `search` verbs, the TUI and the configuration file.
