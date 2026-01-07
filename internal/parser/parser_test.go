package parser

import (
	"testing"
)

func TestParseWord(t *testing.T) {
	p := New("Simple")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	word, ok := node.(*WordNode)
	if !ok {
		t.Fatalf("expected WordNode, got %T", node)
	}
	if word.Value != "simple" {
		t.Errorf("expected 'simple', got %q", word.Value)
	}
}

func TestParseConcat(t *testing.T) {
	p := New("Simple+Banana")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	concat, ok := node.(*ConcatNode)
	if !ok {
		t.Fatalf("expected ConcatNode, got %T", node)
	}
	left, ok := concat.Left.(*WordNode)
	if !ok {
		t.Fatalf("expected left WordNode, got %T", concat.Left)
	}
	if left.Value != "simple" {
		t.Errorf("expected 'simple', got %q", left.Value)
	}
	right, ok := concat.Right.(*WordNode)
	if !ok {
		t.Fatalf("expected right WordNode, got %T", concat.Right)
	}
	if right.Value != "banana" {
		t.Errorf("expected 'banana', got %q", right.Value)
	}
}

func TestParseChoice(t *testing.T) {
	p := New("Simple|Easy|Fast")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	choice, ok := node.(*ChoiceNode)
	if !ok {
		t.Fatalf("expected ChoiceNode, got %T", node)
	}
	if len(choice.Options) != 3 {
		t.Errorf("expected 3 options, got %d", len(choice.Options))
	}
}

func TestParsePrecedence(t *testing.T) {
	// a+b|c should parse as (a+b)|c
	p := New("a+b|c")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	choice, ok := node.(*ChoiceNode)
	if !ok {
		t.Fatalf("expected ChoiceNode at root, got %T", node)
	}
	if len(choice.Options) != 2 {
		t.Errorf("expected 2 options, got %d", len(choice.Options))
	}
	_, ok = choice.Options[0].(*ConcatNode)
	if !ok {
		t.Fatalf("expected first option to be ConcatNode, got %T", choice.Options[0])
	}
}

func TestParseParentheses(t *testing.T) {
	// (a|b)+c should have choice inside concat
	p := New("(a|b)+c")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	concat, ok := node.(*ConcatNode)
	if !ok {
		t.Fatalf("expected ConcatNode at root, got %T", node)
	}
	_, ok = concat.Left.(*ChoiceNode)
	if !ok {
		t.Fatalf("expected left to be ChoiceNode, got %T", concat.Left)
	}
}

func TestParseComplex(t *testing.T) {
	p := New("(Simple|Easy)+Banana+(Pie|Dish)")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should be: Concat(Concat(Choice, Word), Choice)
	concat, ok := node.(*ConcatNode)
	if !ok {
		t.Fatalf("expected ConcatNode at root, got %T", node)
	}
	innerConcat, ok := concat.Left.(*ConcatNode)
	if !ok {
		t.Fatalf("expected inner ConcatNode, got %T", concat.Left)
	}
	_, ok = innerConcat.Left.(*ChoiceNode)
	if !ok {
		t.Fatalf("expected ChoiceNode at left of inner concat, got %T", innerConcat.Left)
	}
}

func TestParseError(t *testing.T) {
	tests := []string{
		"",
		"(",
		"(a",
		"a+",
		"a|",
		"a++b",
		"+a",
	}
	for _, input := range tests {
		p := New(input)
		_, err := p.Parse()
		if err == nil {
			t.Errorf("expected error for input %q, got nil", input)
		}
	}
}
