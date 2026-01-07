package parser

import (
	"fmt"
	"strings"
	"unicode"
)

// Node represents a node in the AST
type Node interface {
	nodeType() string
}

// WordNode represents a single word
type WordNode struct {
	Value string
}

func (w *WordNode) nodeType() string { return "word" }

// ConcatNode represents concatenation (+)
type ConcatNode struct {
	Left  Node
	Right Node
}

func (c *ConcatNode) nodeType() string { return "concat" }

// ChoiceNode represents a choice (|)
type ChoiceNode struct {
	Options []Node
}

func (c *ChoiceNode) nodeType() string { return "choice" }

// Parser holds the parsing state
type Parser struct {
	input string
	pos   int
}

// New creates a new parser
func New(input string) *Parser {
	return &Parser{input: input, pos: 0}
}

// Parse parses the input and returns the AST root
func (p *Parser) Parse() (Node, error) {
	p.skipWhitespace()
	node, err := p.parseChoice()
	if err != nil {
		return nil, err
	}
	p.skipWhitespace()
	if p.pos < len(p.input) {
		return nil, fmt.Errorf("unexpected character at position %d: %c", p.pos, p.input[p.pos])
	}
	return node, nil
}

// parseChoice parses choice expressions (lowest precedence)
func (p *Parser) parseChoice() (Node, error) {
	left, err := p.parseConcat()
	if err != nil {
		return nil, err
	}

	var options []Node
	options = append(options, left)

	for p.peek() == '|' {
		p.consume() // consume '|'
		right, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		options = append(options, right)
	}

	if len(options) == 1 {
		return options[0], nil
	}
	return &ChoiceNode{Options: options}, nil
}

// parseConcat parses concatenation expressions (higher precedence than choice)
func (p *Parser) parseConcat() (Node, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	for p.peek() == '+' {
		p.consume() // consume '+'
		right, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		left = &ConcatNode{Left: left, Right: right}
	}

	return left, nil
}

// parsePrimary parses primary expressions (words or parenthesized expressions)
func (p *Parser) parsePrimary() (Node, error) {
	p.skipWhitespace()

	if p.peek() == '(' {
		p.consume() // consume '('
		node, err := p.parseChoice()
		if err != nil {
			return nil, err
		}
		p.skipWhitespace()
		if p.peek() != ')' {
			return nil, fmt.Errorf("expected ')' at position %d", p.pos)
		}
		p.consume() // consume ')'
		return node, nil
	}

	return p.parseWord()
}

// parseWord parses a word (sequence of letters)
func (p *Parser) parseWord() (Node, error) {
	p.skipWhitespace()
	start := p.pos

	for p.pos < len(p.input) && unicode.IsLetter(rune(p.input[p.pos])) {
		p.pos++
	}

	if p.pos == start {
		if p.pos < len(p.input) {
			return nil, fmt.Errorf("expected word at position %d, got '%c'", p.pos, p.input[p.pos])
		}
		return nil, fmt.Errorf("expected word at position %d, got end of input", p.pos)
	}

	return &WordNode{Value: strings.ToLower(p.input[start:p.pos])}, nil
}

func (p *Parser) peek() byte {
	p.skipWhitespace()
	if p.pos >= len(p.input) {
		return 0
	}
	return p.input[p.pos]
}

func (p *Parser) consume() {
	p.skipWhitespace()
	if p.pos < len(p.input) {
		p.pos++
	}
}

func (p *Parser) skipWhitespace() {
	for p.pos < len(p.input) && unicode.IsSpace(rune(p.input[p.pos])) {
		p.pos++
	}
}
