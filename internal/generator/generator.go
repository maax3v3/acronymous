package generator

import (
	"github.com/maax3v3/acronymous/internal/parser"
)

// Generator generates all possible acronyms from an AST
type Generator struct {
	maxDepth int
}

// New creates a new generator with the given max depth
func New(maxDepth int) *Generator {
	return &Generator{maxDepth: maxDepth}
}

// Generate generates all possible acronyms from the AST
func (g *Generator) Generate(node parser.Node) []string {
	return g.generate(node)
}

func (g *Generator) generate(node parser.Node) []string {
	switch n := node.(type) {
	case *parser.WordNode:
		return g.generateFromWord(n.Value)
	case *parser.ConcatNode:
		return g.generateFromConcat(n)
	case *parser.ChoiceNode:
		return g.generateFromChoice(n)
	default:
		return nil
	}
}

// generateFromWord generates all possible initials from a word up to maxDepth
func (g *Generator) generateFromWord(word string) []string {
	if len(word) == 0 {
		return []string{""}
	}

	var results []string
	maxLen := g.maxDepth
	if maxLen > len(word) {
		maxLen = len(word)
	}

	for i := 1; i <= maxLen; i++ {
		results = append(results, word[:i])
	}

	return results
}

// generateFromConcat generates all combinations of concatenated parts
func (g *Generator) generateFromConcat(node *parser.ConcatNode) []string {
	leftResults := g.generate(node.Left)
	rightResults := g.generate(node.Right)

	var results []string
	for _, left := range leftResults {
		for _, right := range rightResults {
			results = append(results, left+right)
		}
	}

	return results
}

// generateFromChoice generates all alternatives from a choice
func (g *Generator) generateFromChoice(node *parser.ChoiceNode) []string {
	var results []string
	for _, option := range node.Options {
		results = append(results, g.generate(option)...)
	}
	return results
}
