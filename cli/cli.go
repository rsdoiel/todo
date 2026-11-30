// Package cli is the todo command line. Run takes its streams as arguments so
// tests can drive it directly.
package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/rsdoiel/todo"
)

const helpText = `%[1]s(1) user manual | version {version} {release_hash}

# NAME

todo

# SYNOPSIS

todo VERB [OPTIONS]

# DESCRIPTION

todo manages a Markdown TODO.md list and synchronizes its GitHub items
with GitHub issues through the gh cli.

# VERBS

help [VERB]
: show this help, or the help for a verb

version
: show the version

license
: show the license

# EXIT STATUS

0
: success

1
: ran correctly, answer is no

2
: bad command line, nothing attempted

65
: TODO.md is malformed

66
: TODO.md is missing and cannot be created

69
: gh is not installed, not authenticated, or GitHub cannot be reached

70
: a bug, or an error nothing classified

74
: a read or write failed part way

78
: the configuration file is present but wrong
`

/** Run is the todo command line. Errors are printed as one line on stderr,
 * prefixed "todo: ", and mapped to the exit codes in CODING.md.
 *
 * Parameters:
 *   args   ([]string)  — the command line after the program name.
 *   stdin  (io.Reader) — standard input.
 *   stdout (io.Writer) — standard output.
 *   stderr (io.Writer) — standard error.
 *
 * Returns:
 *   int — the process exit status.
 *
 * Example:
 *   os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
 */
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	err := dispatch(args, stdin, stdout)
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "todo: %v\n", err)
	return Classify(err).Code()
}

func dispatch(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return showHelp(stdout)
	}
	verb, rest := args[0], args[1:]
	switch verb {
	case "help", "-h", "-help", "--help":
		if len(rest) > 0 {
			return usageErrorf("no help for %q", strings.Join(rest, " "))
		}
		return showHelp(stdout)
	case "version", "-version", "--version":
		if len(rest) > 0 {
			return usageErrorf("version takes no arguments")
		}
		_, err := fmt.Fprintf(stdout, "todo %s %s\n", todo.Version, todo.ReleaseHash)
		return classedAs(classIO, err)
	case "license", "-license", "--license":
		if len(rest) > 0 {
			return usageErrorf("license takes no arguments")
		}
		_, err := fmt.Fprint(stdout, todo.LicenseText)
		return classedAs(classIO, err)
	}
	if strings.HasPrefix(verb, "-") {
		return usageErrorf("unknown option %q", verb)
	}
	return usageErrorf("unknown verb %q (try: todo help)", verb)
}

func showHelp(stdout io.Writer) error {
	text := todo.FmtHelp(helpText, "todo",
		todo.Version, todo.ReleaseDate, todo.ReleaseHash)
	_, err := fmt.Fprint(stdout, text)
	return classedAs(classIO, err)
}
