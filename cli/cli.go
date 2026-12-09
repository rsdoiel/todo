// Package cli is the todo command line. Run takes its streams as arguments so
// tests can drive it directly.
package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/rsdoiel/todo"
	"github.com/rsdoiel/todo/github"
)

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
	err := dispatch(args, stdin, stdout, stderr)
	if err == nil {
		return 0
	}
	if errors.Is(err, errDiffers) {
		return classNegative.Code()
	}
	fmt.Fprintf(stderr, "todo: %v\n", err)
	return Classify(err).Code()
}

func dispatch(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return showHelp(stdout, "")
	}
	verb, rest := args[0], args[1:]
	switch verb {
	case "help", "-h", "-help", "--help":
		switch len(rest) {
		case 0:
			return showHelp(stdout, "")
		case 1:
			if isHelpFlag(rest[0]) {
				return showHelp(stdout, "help")
			}
			return showHelp(stdout, rest[0])
		}
		return usageErrorf("help takes one topic, got %q", strings.Join(rest, " "))
	case "version", "-version", "--version":
		return noArgsVerb("version", rest, stdout, func() error {
			_, err := fmt.Fprintf(stdout, "todo %s %s\n", todo.Version, todo.ReleaseHash)
			return classedAs(classIO, err)
		})
	case "license", "-license", "--license":
		return noArgsVerb("license", rest, stdout, func() error {
			_, err := fmt.Fprint(stdout, todo.LicenseText)
			return classedAs(classIO, err)
		})
	case "diff":
		return noArgsVerb("diff", rest, stdout, func() error {
			s := &todo.Syncer{Dir: ".", Client: github.New("."), Out: stdout, Err: stderr, DryRun: true}
			sum, err := s.Run()
			if err != nil {
				return err
			}
			d := todo.UnifiedDiff(todo.FileName, todo.FileName+" (after sync)", s.Before, s.After)
			if d == "" && len(s.Actions) == 0 {
				return nil
			}
			if _, err := fmt.Fprint(stdout, d); err != nil {
				return classedAs(classIO, err)
			}
			for _, a := range s.Actions {
				fmt.Fprintln(stdout, a)
			}
			fmt.Fprintf(stdout, "diff: %d added, %d updated, %d checked, %d closed, %d created, %d failed\n",
				sum.Added, sum.Updated, sum.Checked, sum.Closed, sum.Created, sum.Failed)
			return errDiffers
		})
	case "check":
		return noArgsVerb("check", rest, stdout, func() error {
			r, err := todo.Check(".", nil)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(stdout, r)
			return classedAs(classIO, err)
		})
	case "sync":
		return noArgsVerb("sync", rest, stdout, func() error {
			s := &todo.Syncer{Dir: ".", Client: github.New("."), In: stdin, Out: stdout, Err: stderr}
			_, err := s.Run()
			return err
		})
	}
	if strings.HasPrefix(verb, "-") {
		return usageErrorf("unknown option %q (try: todo help)", verb)
	}
	return usageErrorf("unknown verb %q (try: todo help)", verb)
}

// noArgsVerb runs a verb that takes no arguments. A lone -h, -help or --help
// shows the verb's page; any other argument is a usage error, and nothing has
// been attempted when it is reported.
func noArgsVerb(name string, rest []string, stdout io.Writer, run func() error) error {
	switch {
	case len(rest) == 0:
		return run()
	case len(rest) == 1 && isHelpFlag(rest[0]):
		return showHelp(stdout, name)
	case len(rest) == 1 && strings.HasPrefix(rest[0], "-"):
		return usageErrorf("%s: unknown option %q (try: todo help %s)", name, rest[0], name)
	}
	return usageErrorf("%s takes no arguments, got %q", name, strings.Join(rest, " "))
}
