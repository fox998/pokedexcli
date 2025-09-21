package input

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{"  hello   world  ", []string{"hello", "world"}},
		{"foo bar baz", []string{"foo", "bar", "baz"}},
		{"   singleword   ", []string{"singleword"}},
		{"", []string{}},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		for i, word := range actual {
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Failed. Expected %v. Actual %v", expectedWord, word)
			}
		}
	}
}
