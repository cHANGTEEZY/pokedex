package main

import "testing"

type testCase struct {
	input    string
	expected []string
}

func TestCleanInput(t *testing.T) {
	var cases []testCase
	cases = []testCase{
		{
			input:    "  Hello World   ",
			expected: []string{"Hello", "World"},
		},
	}

	for _, c := range cases {
		actualData := cleanInput(c.input)
		if len(actualData) != len(c.expected) {
			t.Errorf("length of result does not match: got %d, expected %d", len(actualData), len(c.expected))
			continue
		}
		for i := range actualData {
			if actualData[i] != c.expected[i] {
				t.Errorf("word at index %d does not match: got %q, expected %q", i, actualData[i], c.expected[i])
			}
		}
	}
}
