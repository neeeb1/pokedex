package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello   	 world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "HeLlO wOrLd",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) == len(c.expected) {
			for i := range actual {
				word := actual[i]
				expectedWord := c.expected[i]

				if word != expectedWord {
					t.Errorf("Clean input failed: expected %s, but got %s", expectedWord, word)
				}
			}
		} else {
			t.Errorf("Clean input failed: len actual and expected slice are not the same")
		}
	}
}
