
# Action Items

- [x] Draft a README.md for the project.
- [ ] Revise the draft README.md for the project.

## GitHub

- [ ] issue #7 missing standard verbs
      I expect my cli with verb/sub-verb syntax to support help, license and version as verbs aliasing the -h, -l, -v standard options.
- [x] issue #1 Prototype the todo cli
      The prototype should contain both a command line DSL and a TUI when completed.
- [x] issue #5 Make the manual page say how to add a new issue and what an item looks like
      Found 2026-12-09 while filing items for cmarkfind and wsfn: `todo.1.md` and `todo-sync.7.md` give "6. Create an issue for an item written `issue #?`" in one line and never show an item. A reader cannot tell from the manual where the item goes or what makes it valid. Add to `todo-sync(7)` (and the `sync` topic text in `cli/help.go`, which the page is built from) a section, with a worked example, that says:
      - an item is a Markdown checkbox line, `- [ ] issue #? Title`, with the title on that line;
      - the body is the lines after it, indented to line up under the title text (six columns after the `-`, per TODO_SPEC.md; any indent is accepted when reading); blank lines at the start and end of a body are dropped; a body line that begins with `#`, `>`, `-`, `+`, `*` or a number and a period is written four columns deeper so it stays body text, and that extra indent is taken off again on the next read (TODO_SPEC.md, Body);
      - it must be under a `## GitHub` (or `## GitHub OWNER/REPO`) heading, and a plain `## GitHub` means the origin remote of the git repository in the current directory; under a `## Project OWNER/N` heading it is `issue OWNER/REPO#?`, and `issue #?` there is exit 65;
      - an `issue #?` item with no title is exit 65, and nothing outside those headings is ever sent to GitHub;
      - after `todo sync` the `?` is replaced by the number GitHub assigns, the item is then an ordinary synchronized item, and a later edit to its title or body is overwritten by GitHub's text (so edit the issue on GitHub, or before the first sync);
      - checking the box (`- [x]`) closes the issue on the next sync, after the closing-comment prompt;
      - run `todo sync` from the directory that holds TODO.md, with gh logged in.
      `TODO_SPEC.md` already has most of this (Creating issues); the manual should not need the spec to be useful. Add the same example to README.md. Check that the example is what `todo sync` really does, on a scratch repository, before it is published.
- [x] issue #6 Make the help system and topics match the current practice in the other programs
      Found 2026-12-09. Today `todo help topics` and `todo help index` are both "no help topic" (the listing is in the error text: `exit-status, help, license, sync, version`), `todo help` alone shows the section 1 page, and the build writes one `todo-TOPIC.7.md` per topic. The other programs have settled on something different, and they differ from each other, so first read what each does and pick one rule:
      - `cmarkfind help index` lists the topics with a line each (name and description), and `cmarkfind help TOPIC` shows the topic; section 7 pages are written per topic, plus an index page;
      - `webserver` and `webaccess` (wsfn v0.1.3) take `-help topics` for the listing so the build can write a page per topic into `docs/`, and a topic is its own page (`webserver-TOPIC.1.md`); this is from wsfn's TODO.md and its `docs/` folder, not run: the `webserver` installed here is v0.0.14 and has no such listing;
      - exit status is a topic that every program has (`todo-exit-status.7.md` exists).
      Decide: the verb and the word for the listing (`help index`, `help topics`, or both accepted, as an alias costs little); a one-line description per topic; the first line the listing prints; `todo help TOPIC` for an unknown topic names where the list is, as cmarkfind does; that a topic's text and its generated page cannot drift (the existing test that checks every exit code is named is the model). Topics to consider adding while here: an `item` or `items` topic for the format in the issue above, and a `headings` topic for `## GitHub` and `## Project`. Keep the generated files as they are made now (`make` writes them from the program's help output); do not hand edit the man pages.
- [x] issue #2 Project view filtered by assignee
      I would like the option of only including Project issues that are assigned to me specifically.  This would allow me to maintain a personal TODO list related to GitHub projects.

      This could be approached as adding a assignee name after the project identifier.
