package main

import (
	"fmt"
	//"strconv"
	"os"
	"encoding/json"
	"math/rand"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/internal/pokeapi"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/constants"
)

func commandExit(_ *config, _ *pokeapi.Client, _ string, _ *map[string]Pokemon) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return fmt.Errorf("Exit command not properly executed")
}

func commandHelp(_ *config, _ *pokeapi.Client, _ string, _ *map[string]Pokemon) error {
	if len(registry) == 0 {
		return fmt.Errorf("Registry not initialized")	
	}
	
	fmt.Println("Welcome to the Pokedex!")
	fmt.Print("Usage:\n\n")
	for _, elem := range registry {
		fmt.Println(elem.name, ": ", elem.description)
	}
	return nil
}

func commandMap(mapConfig *config, client *pokeapi.Client, _ string, _ *map[string]Pokemon) error {
	

	url := mapConfig.NextPage
	value, err := client.ClientGet(url)
	if err != nil {
			return fmt.Errorf("error calling ClientGet: %v", err)
		}

	err = json.Unmarshal(value, &mapConfig)
	if err != nil {
			return fmt.Errorf("error handling unmarshal: %v", err)
		}
	
	for _, line := range mapConfig.Locations {
		fmt.Println(line.Name)
	}
	return nil
}

func commandMapb(mapConfig *config, client *pokeapi.Client, _ string, _ *map[string]Pokemon) error {
	if mapConfig.PrevPage == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	url := mapConfig.PrevPage
	value, err := client.ClientGet(url)
	if err != nil {
			return fmt.Errorf("error calling ClientGet: %v", err)
		}
	
	err = json.Unmarshal(value, &mapConfig)
	if err != nil {
			return fmt.Errorf("error handling unmarshal: %v", err)
		}

	for _, line := range mapConfig.Locations {
		fmt.Println(line.Name)
	}
	return nil
}

func commandExplore(mapConfig *config, client *pokeapi.Client, area string, _ *map[string]Pokemon) error {
	url := constants.Next + "location-area/"
	url = url + area
	
	value, err := client.ClientGet(&url)
	if err != nil {
		return fmt.Errorf("error calling ClientGet: %v", err)
	}
	err = json.Unmarshal(value, &mapConfig)
	if err != nil {
		return fmt.Errorf("error handling unmarshal: %v", err)
	}
	fmt.Printf("Exploring %v...\n", area)
	fmt.Println("Found Pokemon:")
	for _, enc := range mapConfig.PokemonEnc {
		fmt.Println(" - ", enc.Pokemon.Name)
		}
	return nil
}

func commandCatch(mapConfig *config, client *pokeapi.Client, pokemon string, dex *map[string]Pokemon) error {
	if pokemon == "" {
		fmt.Println("Please specify which pokemon to attempt to catch!")
		return nil
	}
	
	
	url := constants.Next + "pokemon/" + pokemon
	value, err := client.ClientGet(&url)
	if err != nil {
		return fmt.Errorf("error calling ClientGet: %v", err)
	}
	
	err = json.Unmarshal(value, &mapConfig)
	if err != nil {
		return fmt.Errorf("error handling unmarshal: %v", err)
	}
	fmt.Printf("Throwing a Pokeball at %v...\n", pokemon)
	//num, err := strconv.Atoi(*mapConfig.PokemonCatchRate)
	//if err != nil {
	//	fmt.Printf("Conversion error %v", err)
	//}
	chance := rand.Intn(mapConfig.PokemonCatchRate)
	if chance > 15 {
		fmt.Println(chance)
		fmt.Printf("%v escaped!\n", pokemon)
		return nil
	}
	fmt.Printf("%v was caught!\n", pokemon)
	(*dex)[pokemon] = Pokemon{
		Name: pokemon,
	}
	
	return nil
}