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
			input:    " hello   world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "   go  is   awesome  ",
			expected: []string{"go", "is", "awesome"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("len(actual) is not the same as expected: %v, actual: %v", len(c.expected), len(actual))
		}
		// Check the length of the actual slice against the expected slice
		// if they don't match, use t.Errorf to print an error message
		// and fail the test
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			// Check each word in the slice
			// if they don't match, use t.Errorf to print an error message
			// and fail the test
			if word != expectedWord {
				t.Errorf("For input '%s', expected word '%s' at index %d, but got '%s'", c.input, expectedWord, i, word)
			}
		}
	}
}
