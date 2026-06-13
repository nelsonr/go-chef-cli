package cmd

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var flagShorthands = map[string]string{
	"h": "help",
	"o": "override",
}

func Parse(args []string) (Command, error) {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		return HelpCommand{}, nil
	}

	flags := parseFlags(args, flagShorthands)
	args = parseNonFlags(args)

	if len(args) == 0 {
		return HelpCommand{}, nil
	}

	return parseGenerateCommand(args, flags)
}

func parseGenerateCommand(args []string, flags map[string]string) (GenerateCommand, error) {
	filePath, err := resolvePath(args)
	if err != nil {
		return GenerateCommand{}, err
	}

	name, err := resolveName(args)
	if err != nil {
		return GenerateCommand{}, err
	}

	langType := "tsx"
	if flags["lang"] == "tsx" || flags["lang"] == "jsx" {
		langType = flags["lang"]
	}

	styleType := "scss"
	if flags["style"] == "scss" || flags["style"] == "css" {
		styleType = flags["style"]
	}

	override := false
	if _, ok := flags["override"]; ok {
		override = true
	}

	result := GenerateCommand{
		Name:      name,
		Path:      filePath,
		LangType:  langType,
		StyleType: styleType,
		Override:  override,
	}

	return result, nil
}

func resolveName(args []string) (string, error) {
	var name string

	if len(args) == 2 {
		name = args[1]
	} else {
		name = args[0]
	}

	r := regexp.MustCompile("^(?:[A-Z][a-z]+)+$")
	nameMatches := r.MatchString(name)
	if !nameMatches {
		return "", fmt.Errorf("Value %q is not a valid component name.\nNames must use the Pascal Case format, e.g., 'Card' or 'MyCard'.", name)
	}
	return name, nil
}

func resolvePath(args []string) (string, error) {
	var filePath string
	var err error

	if len(args) == 2 {
		filePath = args[0]
	} else {
		filePath, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("%v", err)
		}
	}

	return filePath, nil
}

// Parses and returns a map of command line flags.
//
// Accepted patterns:
//
//	--flag val
//	--flag=val
//	--flag
//	-f
func parseFlags(args []string, shortHandsMap map[string]string) map[string]string {
	flags := make(map[string]string, 0)
	flagPattern := regexp.MustCompile(`(?:--?(\w+)[\s=]([a-z]+)|--?(\w+))`)
	matches := flagPattern.FindAllStringSubmatch(strings.Join(args, " "), -1)

	for _, match := range matches {
		k, v := match[1], match[2]

		// The FindAllStringSubmatch method always returns the same number of group slots.
		// Groups that didn't match will be empty strings. In this case, the matches "1" and "2"
		// represent a flag and its value. Match "3" represents a flag with no specified value.
		//
		// It directly correlates with the form of the regular expression.
		if k == "" {
			k = match[3]

			// Replace shorthand flag name with its complete equivalent, e.g., "h" becomes "help".
			// This simplify checking later on since we can just check for the complete key name.
			if key, ok := shortHandsMap[k]; ok {
				k = key
			}
		}
		flags[k] = v
	}

	return flags
}

func parseNonFlags(args []string) []string {
	flagPattern := regexp.MustCompile(`(?:--?(\w+)[\s=]([a-z]+)|--?(\w+))`)
	argsStr := flagPattern.ReplaceAllLiteralString(strings.Join(args, " "), "")

	return strings.Split(strings.TrimSpace(argsStr), " ")
}
