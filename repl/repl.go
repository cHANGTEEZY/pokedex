package main

import "strings"

// small function to remove white spaces from words
func cleanInput(text string) []string {
	var result []string

	result = strings.Fields(text)

	return result
}
