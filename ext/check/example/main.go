// Command example is just the check command, without the syntax check: that takes a JavaScript parser, such as
// jsvm.Settings{}.CheckSyntax of ext/jsvm in place of nil. Point it at an app folder:
//
//	go run ./example check ../../examples/pocketone --from 0.22.10
package main

import (
	"log"

	"github.com/spf13/cobra"
	"pocketone.dev/ext/check"
)

func main() {
	root := &cobra.Command{Use: "example"}
	root.AddCommand(check.NewCommand("example", nil))
	if err := root.Execute(); err != nil {
		log.Fatal(err)
	}
}
