# chef

A CLI tool to scaffold React component files. Generates a component file and a matching stylesheet in one command.

## Usage

```
chef [OPTIONS] [PATH] NAME
```

### Arguments

| Argument | Description |
|----------|-------------|
| `PATH` | Directory where the files will be created. Defaults to the current working directory. |
| `NAME` | Component name in PascalCase, e.g. `Card` or `MyCard`. |

### Options

| Flag | Description |
|------|-------------|
| `-h, --help` | Display help message. |
| `--lang tsx\|jsx` | Language for the component file. Defaults to `tsx`. |
| `--style scss\|css` | Stylesheet file type. Defaults to `scss`. |
| `-o, --override` | Overwrite existing files without prompting. |

## Examples

Generate a TSX component in the current directory:

```sh
chef MyButton
```

Generate a JSX component in a specific path:

```sh
chef ./src/components MyButton --lang jsx
```

Generate with a CSS stylesheet instead of SCSS:

```sh
chef ./src/components Card --style css
```

Force overwrite existing files:

```sh
chef MyButton --override
```

## Output

Running `chef ./src/components Card` produces:

`src/components/Card.tsx`
```tsx
import "./Card.scss";

interface CardProps {
  children: React.ReactNode;
}

export default function Card({ children }: CardProps) {
  return <div>{children}</div>;
}
```

`src/components/Card.scss` — an empty file, ready to style.

## Installation

Requires [Go](https://go.dev/) 1.21+.

```sh
# Build and install to ~/.local/bin
make install

# Build only (outputs ./chef binary)
make build

# Run tests
make test
```
