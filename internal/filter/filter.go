package filter

import (
	"strings"
)

var vowels = map[rune]bool{
	'a': true,
	'e': true,
	'i': true,
	'o': true,
	'u': true,
	'y': true, // treating y as a vowel for readability
}

// IsVowel returns true if the rune is a vowel
func IsVowel(r rune) bool {
	return vowels[r]
}

// IsConsonant returns true if the rune is a consonant
func IsConsonant(r rune) bool {
	r = rune(strings.ToLower(string(r))[0])
	return r >= 'a' && r <= 'z' && !vowels[r]
}

// Filter filters out acronyms with more than maxConsonants consecutive consonants
func Filter(acronyms []string, maxConsonants int) []string {
	var results []string
	for _, acronym := range acronyms {
		if IsValid(acronym, maxConsonants) {
			results = append(results, acronym)
		}
	}
	return results
}

// IsValid returns true if the acronym has at most maxConsonants consecutive consonants
func IsValid(acronym string, maxConsonants int) bool {
	consecutiveConsonants := 0
	for _, r := range strings.ToLower(acronym) {
		if IsConsonant(r) {
			consecutiveConsonants++
			if consecutiveConsonants > maxConsonants {
				return false
			}
		} else {
			consecutiveConsonants = 0
		}
	}
	return true
}
