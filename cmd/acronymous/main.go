package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/maax3v3/acronymous/internal/filter"
	"github.com/maax3v3/acronymous/internal/generator"
	"github.com/maax3v3/acronymous/internal/parser"
)

func main() {
	expr := flag.String("expr", "", "Expression to parse (required)")
	maxDepth := flag.Int("max-depth", 2, "Maximum number of letters taken as initials of a word")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s -expr <expression> [-max-depth <n>]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Generate project names from acronyms based on an expression.\n\n")
		fmt.Fprintf(os.Stderr, "Expression syntax:\n")
		fmt.Fprintf(os.Stderr, "  word            A word to take initials from\n")
		fmt.Fprintf(os.Stderr, "  a+b             Concatenate initials of a and b\n")
		fmt.Fprintf(os.Stderr, "  a|b             Choose between a or b\n")
		fmt.Fprintf(os.Stderr, "  (a|b)+c         Parentheses for grouping\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *expr == "" {
		fmt.Fprintf(os.Stderr, "Error: -expr is required\n\n")
		flag.Usage()
		os.Exit(1)
	}

	if *maxDepth < 1 {
		fmt.Fprintf(os.Stderr, "Error: -max-depth must be at least 1\n")
		os.Exit(1)
	}

	p := parser.New(*expr)
	ast, err := p.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing expression: %v\n", err)
		os.Exit(1)
	}

	gen := generator.New(*maxDepth)
	results := gen.Generate(ast)

	filtered := filter.Filter(results, 2)

	for _, result := range filtered {
		fmt.Println(result)
	}
}
