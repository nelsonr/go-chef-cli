package cmd

import (
	"fmt"
	"os"
	"path"
	"strings"
)

type GenerateCommand struct {
	Name      string
	Path      string
	LangType  string
	StyleType string
	Override  bool
}

const (
	dirPerm  = 0755
	filePerm = 0644
)

func (c GenerateCommand) Execute() {
	contents := c.generateComponent()
	componentFilePath := path.Join(c.Path, fmt.Sprintf("%s.%s", c.Name, strings.ToLower(c.LangType)))
	stylesheetFilePath := path.Join(c.Path, fmt.Sprintf("%s.%s", c.Name, strings.ToLower(c.StyleType)))

	err := os.MkdirAll(c.Path, dirPerm)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
		os.Exit(1)
	}

	files := checkExistingFiles([]string{
		componentFilePath,
		stylesheetFilePath,
	})

	if len(files) > 0 && !c.Override {
		if !confirmOverride(files) {
			fmt.Println("Operation canceled.")
			os.Exit(0)
		}
	}

	err = os.WriteFile(componentFilePath, []byte(contents), filePerm)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
		os.Exit(1)
	}
	fmt.Printf("File written: %s\n", componentFilePath)

	err = os.WriteFile(stylesheetFilePath, []byte(""), filePerm)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
		os.Exit(1)
	}
	fmt.Printf("File written: %s\n", stylesheetFilePath)
}

func (c GenerateCommand) generateComponent() string {
	if c.LangType == "jsx" {
		return c.generateJSXComponent()
	}

	return c.generateTSXComponent()
}

func (c GenerateCommand) generateTSXComponent() string {
	var output strings.Builder

	fmt.Fprintf(&output, "%s", c.generateStyleImport())
	fmt.Fprintf(&output, `interface %sProps {
  children: React.ReactNode;
}

`, c.Name)
	fmt.Fprintf(&output, `export default function %s({ children }: %sProps) {
  return <div>{children}</div>;
}
`, c.Name, c.Name)

	return output.String()
}

func (c GenerateCommand) generateJSXComponent() string {
	var output strings.Builder

	fmt.Fprintf(&output, "%s", c.generateStyleImport())
	fmt.Fprintf(&output, `export default function %s({ children }) {
  return <div>{children}</div>;
}
`, c.Name)

	return output.String()
}

func (c GenerateCommand) generateStyleImport() string {
	return fmt.Sprintf("import \"./%s.%s\";\n\n", c.Name, c.StyleType)
}

func confirmOverride(files []string) bool {
	fmt.Printf("The following file(s) already exist:\n\n")
	for _, f := range files {
		fmt.Printf(" - %s\n", f)
	}
	fmt.Printf("\nOverwrite file(s)? [y/N]: ")
	var input rune
	fmt.Scanf("%c", &input)
	return strings.ToLower(strings.TrimSpace(string(input))) == "y"
}

func checkExistingFiles(files []string) []string {
	result := make([]string, 0, len(files))

	for _, filePath := range files {
		_, err := os.Stat(filePath)
		if err == nil {
			result = append(result, filePath)
		}
	}

	return result
}
