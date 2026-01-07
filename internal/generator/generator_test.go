package generator

import (
	"reflect"
	"sort"
	"testing"

	"github.com/maax3v3/acronymous/internal/parser"
)

func TestGenerateFromWord(t *testing.T) {
	tests := []struct {
		word     string
		maxDepth int
		expected []string
	}{
		{"banana", 1, []string{"b"}},
		{"banana", 2, []string{"b", "ba"}},
		{"banana", 3, []string{"b", "ba", "ban"}},
		{"ab", 3, []string{"a", "ab"}}, // word shorter than maxDepth
	}

	for _, tt := range tests {
		g := New(tt.maxDepth)
		result := g.generateFromWord(tt.word)
		if !reflect.DeepEqual(result, tt.expected) {
			t.Errorf("generateFromWord(%q, %d) = %v, want %v", tt.word, tt.maxDepth, result, tt.expected)
		}
	}
}

func TestGenerateSimpleConcat(t *testing.T) {
	// simple+banana with maxDepth=1 should give "sb"
	p := parser.New("simple+banana")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	g := New(1)
	results := g.Generate(node)
	expected := []string{"sb"}
	if !reflect.DeepEqual(results, expected) {
		t.Errorf("got %v, want %v", results, expected)
	}
}

func TestGenerateSimpleChoice(t *testing.T) {
	// simple|easy with maxDepth=1 should give "s", "e"
	p := parser.New("simple|easy")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	g := New(1)
	results := g.Generate(node)
	sort.Strings(results)
	expected := []string{"e", "s"}
	if !reflect.DeepEqual(results, expected) {
		t.Errorf("got %v, want %v", results, expected)
	}
}

func TestGenerateComplex(t *testing.T) {
	// (Simple|Easy)+Banana+(Pie|Dish) with maxDepth=1
	p := parser.New("(Simple|Easy)+Banana+(Pie|Dish)")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	g := New(1)
	results := g.Generate(node)
	sort.Strings(results)
	expected := []string{"ebd", "ebp", "sbd", "sbp"}
	if !reflect.DeepEqual(results, expected) {
		t.Errorf("got %v, want %v", results, expected)
	}
}

func TestGenerateWithDepth2(t *testing.T) {
	// simple+banana with maxDepth=2
	p := parser.New("simple+banana")
	node, err := p.Parse()
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	g := New(2)
	results := g.Generate(node)
	sort.Strings(results)
	// s+b, s+ba, si+b, si+ba
	expected := []string{"sb", "sba", "sib", "siba"}
	if !reflect.DeepEqual(results, expected) {
		t.Errorf("got %v, want %v", results, expected)
	}
}
