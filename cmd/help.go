package cmd

import "fmt"

const UsageDescription = `Utility tool to 'cook' a new React component.

Usage:

       chef [OPTIONS] [PATH] NAME

Arguments:

       PATH          Where the files will be created. If omitted, the path of the
                     current working directory will be used.

       NAME          Name of the component. It should be follow Pascal Case naming convention
                     where each word starts with a capital letter, e.g., MyCardComponent.

Options:

   -h, --help        Displays this help message.

       --lang        Specify the language of the React component.
                     Accepted values are "tsx" and "jsx". Defaults to "tsx".

       --style       Specify the stylesheet file type of the React component.
                     Accepted values are: "scss" and "css". Defaults to "scss".

   -o, --override    Force files to be overwritten. Use carefully.
`

type HelpCommand struct{}

func (c HelpCommand) Execute() {
	fmt.Print(UsageDescription)
}
