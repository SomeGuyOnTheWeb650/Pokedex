package main

import (
	"strings"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/internal/pokeapi"
)

type cliCommand struct {
	name string
	description string
	callback func(*config, *pokeapi.Client, string, *map[string]Pokemon) error
}


type config struct {
	NextPage *string `json:"next"`
	PrevPage *string `json:"previous"`
	Locations []nameURL `json:"results"`
	PokemonEnc []pokemon_enc `json:"pokemon_encounters"`
	PokemonCatchRate int `json:"base_experience"`
}

type nameURL struct {
	Name string `json:"name"`
	Url string `json:"url`
}

type pokemon_enc struct {
	Pokemon nameURL `json:"pokemon"`
}

type Pokemon struct {
	Name string 
	PokemonCatchRate int `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct{
		Stat nameURL `json:"stat"`
		BaseStat int `json:"base_stat"`
	} `json:"stats"`
	Types []struct{
		Type nameURL `json:"type"`
	} `json:"types"`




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