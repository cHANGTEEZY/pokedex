package main

import "testing"

func TestGreet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "regular name",
			input:    "Ash",
			expected: "Hello, Ash!",
		},
		{
			name:     "empty name falls back to World",
			input:    "",
			expected: "Hello, World!",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := Greet(tc.input); got != tc.expected {
				t.Errorf("Greet(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}
}
