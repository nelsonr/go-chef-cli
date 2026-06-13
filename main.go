package main

import (
	"fmt"
	"os"

	"github.com/nelsonr/go-chef-cli/cmd"
)

func main() {
	args := os.Args[1:]

	command, err := cmd.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	command.Execute()
}
