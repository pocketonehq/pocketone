// Command example is just the check command. Point it at an app folder:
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
	root.AddCommand(check.NewCommand("example"))
	if err := root.Execute(); err != nil {
		log.Fatal(err)
	}
}
