package filter

import (
	"reflect"
	"testing"
)

func TestIsVowel(t *testing.T) {
	vowels := []rune{'a', 'e', 'i', 'o', 'u', 'y'}
	for _, v := range vowels {
		if !IsVowel(v) {
			t.Errorf("expected %c to be a vowel", v)
		}
	}

	consonants := []rune{'b', 'c', 'd', 'f', 'g'}
	for _, c := range consonants {
		if IsVowel(c) {
			t.Errorf("expected %c to not be a vowel", c)
		}
	}
}

func TestIsConsonant(t *testing.T) {
	consonants := []rune{'b', 'c', 'd', 'f', 'g', 'h', 'j', 'k', 'l', 'm', 'n', 'p', 'q', 'r', 's', 't', 'v', 'w', 'x', 'z'}
	for _, c := range consonants {
		if !IsConsonant(c) {
			t.Errorf("expected %c to be a consonant", c)
		}
	}

	vowels := []rune{'a', 'e', 'i', 'o', 'u'}
	for _, v := range vowels {
		if IsConsonant(v) {
			t.Errorf("expected %c to not be a consonant", v)
		}
	}
}

func TestIsValid(t *testing.T) {
	tests := []struct {
		acronym       string
		maxConsonants int
		expected      bool
	}{
		{"pimna", 2, true},   // p-i-m-n-a: max 2 consonants (mn)
		{"pimnra", 2, false}, // p-i-m-n-r-a: 3 consonants (mnr)
		{"ebp", 2, true},     // e-b-p: 2 consonants at end
		{"sbp", 2, false},    // s-b-p: 3 consonants
		{"ebd", 2, true},     // e-b-d: 2 consonants at end
		{"sbd", 2, false},    // s-b-d: 3 consonants
		{"abc", 2, true},     // a-b-c: 2 consonants at end
		{"abcd", 2, false},   // a-b-c-d: 3 consonants
		{"aaa", 2, true},     // all vowels
		{"bbb", 2, false},    // 3 consonants
		{"bb", 2, true},      // 2 consonants
	}

	for _, tt := range tests {
		result := IsValid(tt.acronym, tt.maxConsonants)
		if result != tt.expected {
			t.Errorf("IsValid(%q, %d) = %v, want %v", tt.acronym, tt.maxConsonants, result, tt.expected)
		}
	}
}

func TestFilter(t *testing.T) {
	input := []string{"sbp", "ebp", "sbd", "ebd"}
	expected := []string{"ebp", "ebd"}
	result := Filter(input, 2)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Filter(%v, 2) = %v, want %v", input, result, expected)
	}
}

func TestFilterEmpty(t *testing.T) {
	input := []string{}
	result := Filter(input, 2)
	if len(result) != 0 {
		t.Errorf("Filter([], 2) = %v, want []", result)
	}
}
