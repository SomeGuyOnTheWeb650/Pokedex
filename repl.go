package main

import (
	"strings"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/internal/pokeapi"
)

type cliCommand struct {
	name string
	description string
	callback func(*config, *pokeapi.Client, string) error
}


type config struct {
	NextPage *string `json:"next"`
	PrevPage *string `json:"previous"`
	Locations []nameURL `json:"results"`
	PokemonEnc []pokemon_enc `json:"pokemon_encounters"`
}

type nameURL struct {
	Name string `json:"name"`
	Url string `json:"url`
}

type pokemon_enc struct {
	Pokemon nameURL `json:"pokemon"`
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