// todo keeps a Markdown TODO.md list and synchronizes its GitHub items. The
// work is in package cli.
package main

import (
	"os"

	"github.com/rsdoiel/todo/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
