package main

import (
	"strings"
)

type cliCommand struct {
	name string
	description string
	callback func() error
}


func cleanInput(text string) []string {
	var result []string
	new := strings.ToLower(text)	
	// should make new == a lowercase copy of text
	potResult := strings.Split(new, " ")
	
	for _, word := range potResult {
		word = strings.TrimSpace(word)
		if word != "" {
			result = append(result, word)
		}
	}
	return result
}