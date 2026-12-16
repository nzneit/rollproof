// Command docscheck checks one committed docs page. The runner is wired in a later change.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "docscheck: the runner is not wired yet")
	os.Exit(1)
}
