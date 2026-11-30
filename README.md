
# TODO

This project is a simple tool for making and working with a Markdown base TODO list. Its main feature is an ability to sync TODO items with GitHub via the `gh` cli.

## concept

GitHub provides a tool, `gh`, for command line interaction with the GitHub services. The `todo` cli uses that to retrieve issues and their comments from GitHuib for a specific project (example github.com/rsdoiel/todo). It reads a file in the current directory called TODO.md. It then syncronizes any elements that takes the form of list delimiter, checkbox, `issue {number}`. If the item is checked locally then it closes the open issue on GitHub with the matching issue number. If an issue on GitHub isn't in the TODO list it adds it to the TODO list.

## command line DSL

The `todo` cli implements a verb, sub-verb oriented DSL. The top level verbs are `add`, `delete`, `check`, `uncheck`, `search`, `sync`, `help`, `version` and `license`. 

The command line DSL lets you script TODO actions.

## Options

The todo list has only three options

-h, -help, --help
: Show the main help page with a list of topics. This is an alias for envoking the help verb.

-version
: display the version of the program. This is an alias for envoking the version verb

-license
: display the program's license. This is an alias for envoking the license verb.

## TODO TUI

The TUI is menu driven and interactive. It has a top level menu that shows `add`, `edit`, `save`, `quit`, `help`. The TUI opens in review mode if no verb is provided. From the review mode you see a list of TODO items present in the file. You can navigate through each todo using the up and down arrow keys as well as page up and page down. The TODO display is colorized similar to using the `bat` cli with the language set to `markdown`. The first letter of the top level menu will perform the action.

Menu items that don't apply are greyed out (example you can't check or uncheck a TODO item if the list is empty). 

The status bar at the bottom of the screen shows a count of items in the toodo list, the number checked and the number unchecked.

The space bar will toggle the checked state of the item. A `/` will let you search across items centering the item in the window. `n` will find the next match for the previous search term. `escape` gets you how of search mode. The status bar is replace by the search process when while searching and when search mode has ended it is returned to the original status bar display total items, count of items checked, count of items unchecked. 

When you edit an item the whole item and it's children items are loaded into a temporary buffer and the system's default edit is launched with that item's entry. The default system editor is set in the environment, EDITOR or VISUAL. You can also set the editor in the TODO item's configuration file. The configuration file is a YAML file is `~/.config/todo/config.yaml` on Raspberry Pi OS and Linux systems or the equivallent on macOS and Windows.

The when you've exited your editor, the updated version of the TODO item is shown as a diff with a prompt y/n prompt, `update? y/n`. A "y" or "yes" will update the TODO.md file with the change. A "n" will discard the changes.

To remove an item from the TODO list in interactive mode, "edit" the item. While you your editor delete all the content and save it as an empty buffer. If the editor returns an empty buffer the prompt will be `delete? y/n`. A "y" or "yes" will delete the item from the TODO.md, an "n" will leave it unchanged. " item 
If editing an item will let you remove the item by deleting all its text and saving the buffer empty.

## Synchronizing with GitHub issues

The synchronization process will add open issues to the TODO list. Any TODO list items that have been checked off will be closed on GitHub using the `gh` command after prompting for an optional comment to close with.

Closed GitHub issues are never added to the TODO list, only open ones.

GitHub issues go under the second level heading `GitHub issues`. GitHub project issues go under a third level heading `Project`. items with a `bug` tag go under the th as a second level heading. If a GitHub issue is tagged as a bug it goes under the `bugs` second level heading. If a Github isse

To run the synchronization process you do `todo sync` in the GitHub repository root where that projects TODO.md file exists. If the TODO.md file doesn't exist and the GitHub project has open issues the TODO.md will be created.

## Example TODO.md file for github.com/rsdoiel/todo

```markdown

# Action Items

- [x] Draft a README.md for the project.
- [ ] Revise the draft README.md for the project.

## GitHub

- [ ] issue #1 Prototype the TODO list concept.
      The prototype should contain both a command line DSL and a TUI when completed.

```
