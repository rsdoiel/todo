
# TODO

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
