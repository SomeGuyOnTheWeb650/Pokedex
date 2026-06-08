package main

import (
	"fmt"
	"bufio"
	"os"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/internal/pokeapi"
	"github.com/SomeGuyOnTheWeb650/pokedex_bootdev_project/constants"
	"time"
	
)
// json pokemon_encounters.pokemon.name
var registry map[string]cliCommand

func init() {
	
	registry = make(map[string]cliCommand)

	registry = map[string]cliCommand{
			"exit": {
		name: "exit",
		description: "Exit the Pokedex",
		callback: commandExit,
	},
			"help": {
		name: "help",
		description: "Displays a help message",
		callback: commandHelp,
	},
			"map": {
		name: "map",
		description: "Displays next 20 locations",
		callback: commandMap,
	},
			"mapb": {
				name: "mapb",
				description: "Displays last 20 locations listed",
				callback: commandMapb,
	},
			"explore": {
				name: "explore",
				description: "List pokemon found in area",
				callback: commandExplore,
	},
			"catch": {
				name: "catch",
				description: "Catch a named pokemon",
				callback: commandCatch,
	},
			"inspect": {
				name: "inspect",
				description: "Inspect caught pokemon",
				callback: commandInspect,
	},
			"pokedex": {
				name: "pokedex",
				description: "List caught pokemon",
				callback: commandPokedex,
	},
}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
// SCANNER IS A POINTER
	nxt := constants.Next
	var mapConfig = config{
		NextPage: &nxt,
		PrevPage: nil,
	}
	client := pokeapi.NewClient(10*time.Minute, 5*time.Minute)
	Pokedex := make(map[string]Pokemon)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		// .Scan is making the next input available to other methods in scanner.
		// It is also blocking on input, meaning the loop will no longer update until an input HAPPENS
		data := scanner.Text()
		// data is string
		cleanData := cleanInput(data)
		// cleanData is a slice of strings
		command := cleanData[0]
		var cmd string
		if len(cleanData) > 1 {
			cmd = cleanData[1]
		}
		if _, ok := registry[command]; !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := registry[command].callback(&mapConfig, &client, cmd, &Pokedex); err != nil {
			fmt.Println(err)
		}
	}
}

