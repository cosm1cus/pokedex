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
			input:    "   hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Hello   world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		got := cleanInput(c.input)
		if len(got) != len(c.expected) {
			t.Errorf("lenght don't match: '%v' vs '%v'", got, c.expected)
		}
		for i := range got {
			word := got[i]
			want := c.expected[i]
			if word != want {
				t.Errorf("cleanInput(%v) == %v, expected %v", c.input, got, c.expected)
			}
		}
	}
}
