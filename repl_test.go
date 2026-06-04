package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
	}{
		{
			input:		"	hello world	",
			expected: []string{"hello", "world"},
		},
		{
			input: "Hello world",
			expected: []string{"hello", "world"},
		},
		{
			input: "hello world  ",
			expected: []string{"hello", "world"},
		},
	}
	for i, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Case %d, len actual: %v != len expected: %v", i, len(actual), len(c.expected))
		}
		for ind := range actual {
			word := actual[ind]
			if word != c.expected[ind] {
				t.Errorf("word: %v != expected: %s", word, c.expected[ind])
			}

		}
	}	
}