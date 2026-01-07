# acronymous

A small CLI tool to generate project or idea names from an expression language based on acronyms.

## Features

- **Expression language** with `+`, `|`, and parentheses
- **Max depth** control for how many letters of each word are used
- **Vowel/consonant filter** to avoid unreadable sequences (max 2 consecutive consonants)
- **Simple CLI** built with Go's standard `flag` package

## Project Layout

- **`cmd/acronymous/main.go`**
  - Entry point for the `acronymous` CLI.
- **`internal/acronymous`**
  - Core logic: parser, generator, and filters.
- **Root tests and files**
  - Go tests cover the parser, generator, and filter behavior.

This layout follows a production-style Go project structure using `cmd/` for binaries and `internal/` for non-public packages.

## Expression Language

- **Word**: a sequence of letters, for example `Simple`, `Easy`, `Banana`.
- **Concatenation (`+`)**: concatenates the acronym pieces.
  - Example: `Simple+Banana`.
- **Choice (`|`)**: chooses between alternatives, chainable.
  - Example: `Simple|Easy|Fast`.
- **Parentheses**: control precedence as usual.
  - Example: `(Simple|Easy)+Banana+(Pie|Dish)`.

Operator precedence:

- `+` has higher precedence than `|`.
- Parentheses can override precedence.

## Max Depth (initials length)

The `-max-depth` option limits how many initial letters of each word can be used.

For example, with the word `Banana`:

- `-max-depth 1` → `b`
- `-max-depth 2` → `b`, `ba`
- `-max-depth 3` → `b`, `ba`, `ban`

Depth is a maximum, not exact: mixed depths across words are allowed.

## Vowel / Consonant Filter

Results are filtered to reject acronyms that have more than 2 consecutive consonants.

- "pimna" → accepted
- "pimnra" → rejected (three consecutive consonants)

## Installation

From the project root:

```bash
go build ./cmd/acronymous
```

This produces an `acronymous` binary in the current directory.

To install `acronymous` globally into your `GOBIN` (or `GOPATH/bin`) so it is available on your `PATH`:

```bash
go install github.com/maax3v3/acronymous/cmd/acronymous@latest
```

## Usage

Basic usage:

```bash
./acronymous -expr "(Simple|Easy)+Banana+(Pie|Dish)" -max-depth 1
```

Output (one acronym per line):

```text
ebp
ebd
```

Options:

- `-expr <expr>`
  - Required. The expression to parse.
- `-max-depth <n>`
  - Optional. Maximum number of letters taken as initials of a word. Default: `2`.

Help:

```bash
./acronymous -h
```

## Development

Run tests from the project root:

```bash
go test ./...
```

You can experiment with new expressions by calling the binary directly with different `-expr` and `-max-depth` values.
