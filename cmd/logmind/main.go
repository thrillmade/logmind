// Command logmind keeps the reasons behind a project's changes.
package main

import (
	"os"

	"github.com/thrillmade/logmind/v2/internal/cli"
)

func main() {
	os.Exit(cli.Run(".", os.Args[1:], os.Stdout, os.Stderr))
}
