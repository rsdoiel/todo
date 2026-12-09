package cli

import (
	"errors"
	"fmt"

	"github.com/rsdoiel/todo"
	"github.com/rsdoiel/todo/github"
)

/** exitClass is the exit class of a command, per the workspace exit-code
 * convention (CODING.md, workspace DR-0003).
 */
type exitClass int

const (
	classOK          exitClass = iota // success
	classNegative                     // ran correctly, answer is no
	classUsage                        // bad command line, nothing attempted
	classData                         // content read is wrong
	classNoInput                      // a named input is missing or unreadable
	classUnavailable                  // a needed service cannot be reached
	classInternal                     // a bug, or an error nothing classified
	classIO                           // a read or write failed part way
	classConfig                       // a configuration file is present but wrong
)

var classNames = map[exitClass]string{
	classOK: "ok", classNegative: "negative", classUsage: "usage",
	classData: "data", classNoInput: "no_input", classUnavailable: "unavailable",
	classInternal: "internal", classIO: "io", classConfig: "config",
}

var classCodes = map[exitClass]int{
	classOK: 0, classNegative: 1, classUsage: 2, classData: 65,
	classNoInput: 66, classUnavailable: 69, classInternal: 70,
	classIO: 74, classConfig: 78,
}

// String returns the class name used in documentation, such as "no_input".
func (c exitClass) String() string { return classNames[c] }

/** Code returns the process exit status for the class.
 *
 * Returns:
 *   int — 0, 1, 2, 65, 66, 69, 70, 74 or 78.
 *
 * Example:
 *   os.Exit(classData.Code()) // 65
 */
func (c exitClass) Code() int { return classCodes[c] }

// classedError carries an exit class with an error. Classification happens
// where the error is made, never by matching message text.
type classedError struct {
	class exitClass
	err   error
}

func (c *classedError) Error() string { return c.err.Error() }
func (c *classedError) Unwrap() error { return c.err }

/** classedAs marks an existing error with a class and leaves nil alone. The
 * outermost class wins.
 *
 * Parameters:
 *   class (exitClass) — the class to give the error.
 *   err   (error)     — the error to mark, or nil.
 *
 * Returns:
 *   error — nil for a nil err, otherwise a *classedError wrapping err.
 *
 * Example:
 *   return classedAs(classIO, fmt.Errorf("%s: %w", path, err))
 */
func classedAs(class exitClass, err error) error {
	if err == nil {
		return nil
	}
	return &classedError{class: class, err: err}
}

func classErrorf(class exitClass, format string, a ...any) error {
	return &classedError{class: class, err: fmt.Errorf(format, a...)}
}

func usageErrorf(format string, a ...any) error { return classErrorf(classUsage, format, a...) }
func dataErrorf(format string, a ...any) error  { return classErrorf(classData, format, a...) }
func noInputErrorf(format string, a ...any) error {
	return classErrorf(classNoInput, format, a...)
}
func unavailableErrorf(format string, a ...any) error {
	return classErrorf(classUnavailable, format, a...)
}
func ioErrorf(format string, a ...any) error { return classErrorf(classIO, format, a...) }

// errDiffers is what `todo diff` returns when a sync would change something:
// exit 1, with nothing on standard error.
var errDiffers = classErrorf(classNegative, "a sync would change something")

func negativeErrorf(format string, a ...any) error { return classErrorf(classNegative, format, a...) }

/** Classify returns the exit class of err: classOK for nil, the class of the
 * outermost classed error it wraps, else classInternal.
 *
 * Parameters:
 *   err (error) — the error to classify, or nil.
 *
 * Returns:
 *   exitClass — the class to exit with.
 *
 * Example:
 *   os.Exit(Classify(err).Code())
 */
func Classify(err error) exitClass {
	if err == nil {
		return classOK
	}
	var ce *classedError
	if errors.As(err, &ce) {
		return ce.class
	}
	switch {
	case errors.Is(err, github.ErrNotInstalled), errors.Is(err, github.ErrNotAuthenticated), errors.Is(err, github.ErrUnreachable), errors.Is(err, github.ErrMissingScope):
		return classUnavailable
	case errors.Is(err, github.ErrNoRemote), errors.Is(err, todo.ErrMissing):
		return classNoInput
	case errors.Is(err, github.ErrCommand), errors.Is(err, todo.ErrWrite):
		return classIO
	}
	var pe *todo.ParseError
	if errors.As(err, &pe) {
		return classData
	}
	return classInternal
}
